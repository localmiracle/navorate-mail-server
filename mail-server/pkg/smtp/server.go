package smtp

import (
	"bufio"
	"fmt"
	"log"
	"mail-server/internal/models"
	"mail-server/pkg/database"
	"net"
	"strings"
	"time"
)

type Server struct {
	host     string
	port     int
	domain   string
	mainMail string
	db       database.DatabaseInterface
}

type Session struct {
	server *Server
	conn   net.Conn
	from   string
	to     []string
	data   string
}

func New(host string, port int, domain, mainMail string, db database.DatabaseInterface) *Server {
	return &Server{
		host:     host,
		port:     port,
		domain:   domain,
		mainMail: mainMail,
		db:       db,
	}
}

func (s *Server) Start() error {
	addr := fmt.Sprintf("%s:%d", s.host, s.port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	log.Printf("SMTP server listening on %s", addr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %v", err)
			continue
		}

		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	session := &Session{
		server: s,
		conn:   conn,
		to:     make([]string, 0),
	}

	// Приветствие
	session.write("220 " + s.domain + " ESMTP Mail Server Ready")

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := scanner.Text()
		if err := session.handleCommand(line); err != nil {
			log.Printf("Error handling command: %v", err)
			break
		}
	}
}

func (s *Session) handleCommand(line string) error {
	parts := strings.Fields(line)
	if len(parts) == 0 {
		return s.write("500 Syntax error")
	}

	command := strings.ToUpper(parts[0])

	switch command {
	case "HELO", "EHLO":
		return s.write("250 " + s.server.domain + " Hello")
	case "MAIL":
		if len(parts) < 2 || !strings.HasPrefix(parts[1], "FROM:") {
			return s.write("500 Syntax error in MAIL command")
		}
		s.from = strings.TrimPrefix(parts[1], "FROM:")
		return s.write("250 OK")
	case "RCPT":
		if len(parts) < 2 || !strings.HasPrefix(parts[1], "TO:") {
			return s.write("500 Syntax error in RCPT command")
		}
		to := strings.TrimPrefix(parts[1], "TO:")
		s.to = append(s.to, to)
		return s.write("250 OK")
	case "DATA":
		s.write("354 Start mail input; end with <CRLF>.<CRLF>")
		return s.handleData()
	case "QUIT":
		s.write("221 Bye")
		return fmt.Errorf("client quit")
	default:
		return s.write("500 Unknown command")
	}
}

func (s *Session) handleData() error {
	var data strings.Builder
	scanner := bufio.NewScanner(s.conn)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "." {
			break
		}
		data.WriteString(line + "\n")
	}

	s.data = data.String()
	return s.processMail()
}

func (s *Session) processMail() error {
	// Парсим письмо
	mail := s.parseMail()

	// Сохраняем в базу данных
	if err := s.server.db.CreateMail(&mail); err != nil {
		log.Printf("Error saving mail: %v", err)
		return s.write("550 Mail delivery failed")
	}

	// Обновляем счетчик виртуального адреса
	s.server.updateVirtualAddressCount(mail.ForwardedFrom)

	log.Printf("Mail received: %s -> %s (forwarded from %s)", mail.From, mail.To, mail.ForwardedFrom)
	return s.write("250 Mail queued for delivery")
}

func (s *Session) parseMail() models.Mail {
	lines := strings.Split(s.data, "\n")

	mail := models.Mail{
		From:          s.from,
		To:            s.server.mainMail,
		ForwardedFrom: s.to[0], // Первый получатель - это виртуальный адрес
		Date:          time.Now(),
	}

	// Парсим заголовки
	inHeaders := true
	bodyStart := 0

	for i, line := range lines {
		if inHeaders {
			if line == "" {
				inHeaders = false
				bodyStart = i + 1
				continue
			}

			if strings.HasPrefix(strings.ToLower(line), "subject:") {
				mail.Subject = strings.TrimSpace(strings.TrimPrefix(line, "Subject:"))
			}
		}
	}

	// Тело письма
	if bodyStart < len(lines) {
		body := strings.Join(lines[bodyStart:], "\n")
		mail.Body = body

		// Создаем превью (первые 100 символов)
		preview := strings.ReplaceAll(body, "\n", " ")
		if len(preview) > 100 {
			preview = preview[:100] + "..."
		}
		mail.Preview = preview
	}

	return mail
}

func (s *Server) updateVirtualAddressCount(address string) {
	s.db.UpdateVirtualAddressCount(address)
}

func (s *Session) write(message string) error {
	_, err := fmt.Fprintf(s.conn, "%s\r\n", message)
	return err
}

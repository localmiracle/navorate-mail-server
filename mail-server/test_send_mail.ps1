# PowerShell скрипт для тестирования SMTP сервера
# Отправляет тестовое письмо на локальный сервер

$smtpServer = "localhost"
$smtpPort = 25
$from = "test@example.com"
$to = "random1@navorate.com"
$subject = "Test Email from PowerShell"
$body = "This is a test email sent via PowerShell to verify SMTP server is working correctly."

try {
    $tcpClient = New-Object System.Net.Sockets.TcpClient
    $tcpClient.Connect($smtpServer, $smtpPort)
    
    $stream = $tcpClient.GetStream()
    $reader = New-Object System.IO.StreamReader($stream)
    $writer = New-Object System.IO.StreamWriter($stream)
    $writer.AutoFlush = $true
    
    # Read greeting
    $response = $reader.ReadLine()
    Write-Host "Server: $response"
    
    # HELO
    $writer.WriteLine("HELO localhost")
    $response = $reader.ReadLine()
    Write-Host "Server: $response"
    
    # MAIL FROM
    $writer.WriteLine("MAIL FROM:$from")
    $response = $reader.ReadLine()
    Write-Host "Server: $response"
    
    # RCPT TO
    $writer.WriteLine("RCPT TO:$to")
    $response = $reader.ReadLine()
    Write-Host "Server: $response"
    
    # DATA
    $writer.WriteLine("DATA")
    $response = $reader.ReadLine()
    Write-Host "Server: $response"
    
    # Email content
    $writer.WriteLine("From: $from")
    $writer.WriteLine("To: $to")
    $writer.WriteLine("Subject: $subject")
    $writer.WriteLine("")
    $writer.WriteLine($body)
    $writer.WriteLine(".")
    $response = $reader.ReadLine()
    Write-Host "Server: $response"
    
    # QUIT
    $writer.WriteLine("QUIT")
    $response = $reader.ReadLine()
    Write-Host "Server: $response"
    
    $writer.Close()
    $reader.Close()
    $tcpClient.Close()
    
    Write-Host "`nEmail sent successfully!" -ForegroundColor Green
}
catch {
    Write-Host "Error: $_" -ForegroundColor Red
}


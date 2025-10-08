import { useState, useEffect } from "react";
import { Mail, LogOut } from "lucide-react";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import api from "@/services/api";

export default function MailDashboardModern() {
  const [loggedIn, setLoggedIn] = useState(false);
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [selectedMail, setSelectedMail] = useState(null);
  const [search, setSearch] = useState("");
  const [mails, setMails] = useState([]);
  const [loading, setLoading] = useState(false);

  const mockMails = [
    { id: 1, from: "infotech@company.com", forwardedFrom: "random1@yourdomain.com", to: "главнаяпочта@ourdomain.com", subject: "Новый заказ от клиента", preview: "Здравствуйте, хотел бы уточнить детали по заказу...", body: "Полное письмо: Здравствуйте, хотел бы уточнить детали по заказу на 25 октября...", date: "08.10.2025 11:42" },
    { id: 2, from: "jobs@company.com", forwardedFrom: "random2@yourdomain.com", to: "главнаяпочта@ourdomain.com", subject: "Приглашение на собеседование", preview: "Рады сообщить, что вы приглашены на интервью...", body: "Полное письмо: Рады сообщить, что вы приглашены на интервью на должность backend-разработчика...", date: "08.10.2025 10:15" },
    { id: 3, from: "support@company.com", forwardedFrom: "random3@yourdomain.com", to: "главнаяпочта@ourdomain.com", subject: "Ответ на ваш запрос", preview: "Мы обработали ваш запрос и готовы ответить...", body: "Полное письмо: Мы обработали ваш запрос и готовы ответить на все вопросы, которые у вас возникли...", date: "07.10.2025 16:30" },
    { id: 4, from: "marketing@company.com", forwardedFrom: "random4@yourdomain.com", to: "главнаяпочта@ourdomain.com", subject: "Новое предложение для клиентов", preview: "Специальная акция для наших клиентов...", body: "Полное письмо: Специальная акция для наших клиентов действует с 10 по 20 октября...", date: "07.10.2025 14:20" },
    { id: 5, from: "alerts@company.com", forwardedFrom: "random5@yourdomain.com", to: "главнаяпочта@ourdomain.com", subject: "Системное уведомление", preview: "Обновление системы будет проведено...", body: "Полное письмо: Обновление системы будет проведено 09.10.2025 с 02:00 до 04:00, возможны кратковременные перебои...", date: "07.10.2025 09:00" },
    { id: 6, from: "info@company.com", forwardedFrom: "random6@yourdomain.com", to: "главнаяпочта@ourdomain.com", subject: "Еженедельная рассылка новостей", preview: "В этом выпуске мы расскажем о последних новостях...", body: "Полное письмо: В этом выпуске мы расскажем о последних новостях компании и важных событиях на рынке...", date: "06.10.2025 18:45" },
    { id: 7, from: "finance@company.com", forwardedFrom: "random7@yourdomain.com", to: "главнаяпочта@ourdomain.com", subject: "Счет на оплату", preview: "Просим оплатить счет за предоставленные услуги...", body: "Полное письмо: Просим оплатить счет №12345 за предоставленные услуги до 15.10.2025...", date: "06.10.2025 12:10" },
    { id: 8, from: "hr@company.com", forwardedFrom: "random8@yourdomain.com", to: "главнаяпочта@ourdomain.com", subject: "Напоминание о собеседовании", preview: "Напоминаем, что ваше собеседование назначено на...", body: "Полное письмо: Напоминаем, что ваше собеседование на позицию frontend-разработчика назначено на 10.10.2025 в 14:00...", date: "05.10.2025 17:00" },
    { id: 9, from: "events@company.com", forwardedFrom: "random9@yourdomain.com", to: "главнаяпочта@ourdomain.com", subject: "Приглашение на вебинар", preview: "Приглашаем вас на онлайн-вебинар...", body: "Полное письмо: Приглашаем вас на онлайн-вебинар по новым возможностям платформы 12.10.2025...", date: "05.10.2025 10:25" },
    { id: 10, from: "team@company.com", forwardedFrom: "random10@yourdomain.com", to: "главнаяпочта@ourdomain.com", subject: "Обновление проекта", preview: "В проект внесены следующие изменения...", body: "Полное письмо: В проект внесены следующие изменения: исправлены баги, добавлены новые функции...", date: "04.10.2025 15:30" },
    { id: 11, from: "news@company.com", forwardedFrom: "random11@yourdomain.com", to: "главнаяпочта@ourdomain.com", subject: "Ежемесячный отчет", preview: "Ваш ежемесячный отчет готов к просмотру...", body: "Полное письмо: Ваш ежемесячный отчет по активности пользователей готов. Смотрите прикрепленный файл...", date: "04.10.2025 09:50" },
    { id: 12, from: "service@company.com", forwardedFrom: "random12@yourdomain.com", to: "главнаяпочта@ourdomain.com", subject: "Подтверждение регистрации", preview: "Вы успешно зарегистрировались в нашей системе...", body: "Полное письмо: Вы успешно зарегистрировались в нашей системе. Для подтверждения аккаунта перейдите по ссылке...", date: "03.10.2025 20:15" },
    { id: 13, from: "offers@company.com", forwardedFrom: "random13@yourdomain.com", to: "главнаяпочта@ourdomain.com", subject: "Специальное предложение", preview: "Только для вас уникальная скидка...", body: "Полное письмо: Только для вас уникальная скидка на наши продукты до конца месяца...", date: "03.10.2025 13:40" },
    { id: 14, from: "support@company.com", forwardedFrom: "random14@yourdomain.com", to: "главнаяпочта@ourdomain.com", subject: "Обновление статуса заявки", preview: "Ваша заявка была обработана...", body: "Полное письмо: Ваша заявка №789 была обработана, и вы можете ознакомиться с результатами в личном кабинете...", date: "02.10.2025 11:05" },
    { id: 15, from: "alerts@company.com", forwardedFrom: "random15@yourdomain.com", to: "главнаяпочта@ourdomain.com", subject: "Важное уведомление", preview: "Пожалуйста, обратите внимание на важную информацию...", body: "Полное письмо: Пожалуйста, обратите внимание на важную информацию о безопасности аккаунта...", date: "02.10.2025 08:30" },
  ];

  // Загрузка писем из API при входе
  useEffect(() => {
    if (loggedIn) {
      loadMails();
      // Подключаем WebSocket для real-time обновлений
      const ws = api.connectWebSocket((message) => {
        if (message.type === 'new_mail') {
          loadMails(); // Перезагружаем список при новом письме
        }
      });
      return () => ws?.close();
    }
  }, [loggedIn]);

  const loadMails = async () => {
    try {
      setLoading(true);
      const response = await api.getMails(1, 100, '');
      setMails(response.mails || mockMails);
    } catch (error) {
      console.error('Error loading mails:', error);
      setMails(mockMails); // Fallback на моковые данные
    } finally {
      setLoading(false);
    }
  };

  const displayMails = mails.length > 0 ? mails : mockMails;
  const filteredMails = displayMails.filter(
    (m) =>
      m.subject.toLowerCase().includes(search.toLowerCase()) ||
      m.from.toLowerCase().includes(search.toLowerCase()) ||
      m.forwardedFrom.toLowerCase().includes(search.toLowerCase()) ||
      m.to.toLowerCase().includes(search.toLowerCase())
  );

  if (!loggedIn) {
    return (
      <div className="flex h-screen w-full items-center justify-center login-container">
        <Card className="login-card">
          <CardHeader className="text-center">
            <Mail className="mx-auto mb-3 mail-icon" />
            <CardTitle className="text-2xl font-semibold">Mail Server Login</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <Input placeholder="Логин" value={username} onChange={(e) => setUsername(e.target.value)} />
            <Input type="password" placeholder="Пароль" value={password} onChange={(e) => setPassword(e.target.value)} />
            <Button
              className="w-full"
              onClick={() => {
                if (username === "admin" && password === "admin") setLoggedIn(true);
              }}
            >
              Войти
            </Button>
          </CardContent>
        </Card>
      </div>
    );
  }

  return (
    <div className="flex h-screen bg-gray-50 mobile-layout">
      {/* Список писем */}
      <div className="w-1/3 border-r bg-white shadow-lg mail-sidebar">
        <div className="flex items-center justify-between p-4 border-b bg-gray-100">
          <h2 className="text-lg font-semibold text-gray-800 flex items-center gap-2">
            <Mail className="mail-list-icon" /> Почта
          </h2>
          <Button variant="ghost" size="sm" onClick={() => setLoggedIn(false)}>
            <LogOut className="logout-icon" />
          </Button>
        </div>
        <div className="p-3">
          <Input
            placeholder="Поиск писем..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        </div>
        <div className="overflow-y-auto mail-list-container">
          {filteredMails.map((mail) => (
            <div
              key={mail.id}
              onClick={() => setSelectedMail(mail)}
              className={`mail-item cursor-pointer transition-colors ${
                selectedMail?.id === mail.id ? "selected" : ""
              }`}
            >
              <p className="text-xs text-blue-500">
                <span className="font-medium">{mail.from}</span> → {mail.forwardedFrom}
              </p>
              <p className="font-semibold text-gray-800 truncate">{mail.subject}</p>
              <p className="text-sm text-gray-600 truncate">{mail.preview}</p>
              <p className="text-xs text-gray-400 mt-1">{mail.date}</p>
            </div>
          ))}
        </div>
      </div>

      {/* Разделитель */}
      <div className="w-px bg-gray-200"></div>

      {/* Просмотр письма */}
      <div className="flex-1 flex flex-col bg-white mail-content">
        {selectedMail ? (
          <div className="p-8 overflow-y-auto">
            <h2 className="text-2xl font-semibold text-gray-900 mb-2">{selectedMail.subject}</h2>
            <div className="mb-4 text-sm text-gray-600">
              <p>
                <span className="font-medium text-gray-800">От:</span> {selectedMail.from}
              </p>
              <p>
                <span className="font-medium text-gray-800">На:</span> {selectedMail.to} | <span className="font-medium text-gray-800">Переслано с:</span> {selectedMail.forwardedFrom}
              </p>
              <p className="text-xs text-gray-400 mt-1">{selectedMail.date}</p>
            </div>
            <p className="text-sm text-gray-700 leading-relaxed whitespace-pre-line">{selectedMail.body}</p>
          </div>
        ) : (
          <div className="flex flex-1 items-center justify-center text-gray-400">Выберите письмо</div>
        )}
      </div>
    </div>
  );
}

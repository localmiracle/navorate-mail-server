const API_BASE_URL = 'http://localhost:8080/api';
const WS_URL = 'ws://localhost:8080/ws';

class MailAPI {
  // Получить список писем
  async getMails(page = 1, limit = 10, search = '') {
    const params = new URLSearchParams({ page, limit, search });
    const response = await fetch(`${API_BASE_URL}/mails?${params}`);
    if (!response.ok) throw new Error('Failed to fetch mails');
    return response.json();
  }

  // Получить конкретное письмо
  async getMail(id) {
    const response = await fetch(`${API_BASE_URL}/mails/${id}`);
    if (!response.ok) throw new Error('Failed to fetch mail');
    return response.json();
  }

  // Отметить письмо как прочитанное
  async markAsRead(id) {
    const response = await fetch(`${API_BASE_URL}/mails/${id}/read`, {
      method: 'PUT',
    });
    if (!response.ok) throw new Error('Failed to mark mail as read');
    return response.json();
  }

  // Удалить письмо
  async deleteMail(id) {
    const response = await fetch(`${API_BASE_URL}/mails/${id}`, {
      method: 'DELETE',
    });
    if (!response.ok) throw new Error('Failed to delete mail');
    return response.json();
  }

  // Получить статистику
  async getStats() {
    const response = await fetch(`${API_BASE_URL}/stats`);
    if (!response.ok) throw new Error('Failed to fetch stats');
    return response.json();
  }

  // Получить виртуальные адреса
  async getVirtualAddresses() {
    const response = await fetch(`${API_BASE_URL}/virtual-addresses`);
    if (!response.ok) throw new Error('Failed to fetch virtual addresses');
    return response.json();
  }

  // Создать виртуальный адрес
  async createVirtualAddress(address, mainMail) {
    const response = await fetch(`${API_BASE_URL}/virtual-addresses`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ address, mainMail }),
    });
    if (!response.ok) throw new Error('Failed to create virtual address');
    return response.json();
  }

  // Сгенерировать случайный виртуальный адрес
  async generateVirtualAddress(domain, mainMail) {
    const response = await fetch(`${API_BASE_URL}/virtual-addresses/generate`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ domain, mainMail }),
    });
    if (!response.ok) throw new Error('Failed to generate virtual address');
    return response.json();
  }

  // Обновить виртуальный адрес (активировать/деактивировать)
  async updateVirtualAddress(id, active) {
    const response = await fetch(`${API_BASE_URL}/virtual-addresses/${id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ active }),
    });
    if (!response.ok) throw new Error('Failed to update virtual address');
    return response.json();
  }

  // Удалить виртуальный адрес
  async deleteVirtualAddress(id) {
    const response = await fetch(`${API_BASE_URL}/virtual-addresses/${id}`, {
      method: 'DELETE',
    });
    if (!response.ok) throw new Error('Failed to delete virtual address');
    return response.json();
  }

  // WebSocket подключение
  connectWebSocket(onMessage) {
    const ws = new WebSocket(WS_URL);

    ws.onopen = () => {
      console.log('WebSocket connected');
    };

    ws.onmessage = (event) => {
      const message = JSON.parse(event.data);
      onMessage(message);
    };

    ws.onerror = (error) => {
      console.error('WebSocket error:', error);
    };

    ws.onclose = () => {
      console.log('WebSocket disconnected');
      // Переподключение через 3 секунды
      setTimeout(() => this.connectWebSocket(onMessage), 3000);
    };

    return ws;
  }
}

export default new MailAPI();


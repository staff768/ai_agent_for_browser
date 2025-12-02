# AI Browser Agent

Автономный AI-агент на Go, который управляет веб-браузером для выполнения сложных многошаговых задач без предварительных сценариев.

## Возможности

- **Полная автономность** - агент самостоятельно определяет последовательность действий
- **Динамическое взаимодействие** - нет hardcoded селекторов или URL
- **Security Layer** - запрашивает подтверждение перед деструктивными действиями
- **Адаптивность** - обрабатывает ошибки и меняет стратегию
- **Vision-based элементы** - использует Set-of-Mark Prompting для точного взаимодействия
- **Структурированное мышление** - Chain of Thought для осознанных решений

## Примеры задач

```
Прочитай последние 10 писем в gmail почте и удали спам
Закажи BBQ-бургер из моего любимого ресторана
Найди на GitHub репозитории по ключевому слову "AI agent"
```

## Быстрый старт

### 1. Установите зависимости

```bash
go mod tidy
```

### 2. Установите браузер Playwright

```bash
go run github.com/playwright-community/playwright-go/cmd/playwright@latest install --with-deps chromium
```

Или для Firefox:
```bash
go run github.com/playwright-community/playwright-go/cmd/playwright@latest install --with-deps firefox
```

### 3. Настройте API ключ

Получите API ключ от Anthropic: https://console.anthropic.com/

**Windows (PowerShell):**
```powershell
$env:ANTHROPIC_API_KEY="ваш-ключ-от-anthropic"
```

**Windows (CMD):**
```cmd
set ANTHROPIC_API_KEY=ваш-ключ-от-anthropic
```

**Linux/macOS:**
```bash
export ANTHROPIC_API_KEY="ваш-ключ-от-anthropic"
```

### 4. Выберите браузер (опционально)

По умолчанию используется Chrome/Chromium. Для изменения:

```bash
# Windows PowerShell
$env:BROWSER_TYPE="chromium"

# Linux/macOS
export BROWSER_TYPE="chromium"
```

### 5. Запустите агента

```bash
go run main.go
```

Или скомпилируйте:
```bash
go build -o ai-agent.exe .
./ai-agent.exe
```

### 6. Первый запуск

При первом запуске:
1. Откроется окно браузера
2. Вручную войдите в нужные сервисы (Gmail и т.д.)
3. Профиль сохранится и будет использоваться при следующих запусках
4. Введите задачу в терминале

## Как это работает

```
Вы: "Прочитай последние 5 писем в gmail и удали спам"
    ↓
[Агент анализирует задачу]
    ↓
[Цикл мышления: max 30 итераций]
    ├─ GOAL: Переосмысливает цель
    ├─ OBSERVATION: Анализирует что видит
    ├─ THOUGHT: Принимает решение
    ├─ PLAN: Планирует на 2-3 шага
    ├─ RISK: Выявляет риски
    └─ ACTION: Использует инструменты
    ↓
[Запрашивает подтверждение для деструктивных действий]
    ↓
[Выполняет задачу]
    ↓
[Отчет о завершении]
```

## Архитектура

### Структура проекта

```
AI_Agent_Test_Task/
├── main.go              # CLI интерфейс, точка входа
├── agent/
│   ├── agent.go        # Основной агент + Claude API
│   └── tools.go        # Определения инструментов
├── browser/
│   └── browser.go      # Playwright браузер менеджер
├── go.mod
└── README.md
```

### Ключевые компоненты

#### 1. Agent (agent/agent.go)
Основной управляющий компонент:
- Взаимодействие с Claude API (Anthropic)
- Цикл мышления и принятия решений (до 30 итераций)
- Обработка tool calling
- Security layer с подтверждением действий
- Chain of Thought reasoning
- Управление контекстом задачи

#### 2. Browser Manager (browser/browser.go)
Управление веб-браузером через Playwright:
- Запуск и управление браузером (Chromium/Firefox)
- Persistent сессии (сохранение cookies, авторизаций)
- Извлечение информации со страниц
- Динамический поиск элементов
- Set-of-Mark визуальные метки на элементах
- Взаимодействие с элементами (клик, ввод текста)

#### 3. Tools (agent/tools.go)
Набор из 12 инструментов для агента:

**Навигация:**
- `navigate_to` - переход по URL
- `get_page_info` - получение текста страницы
- `get_current_url` - проверка текущего URL

**Vision-based взаимодействие:**
- `get_visual_elements` - добавление визуальных меток (Set-of-Mark)
- `click_element_by_id` - клик по элементу с визуальной меткой

**Классическое взаимодействие:**
- `get_interactive_elements` - список интерактивных элементов
- `click_element` - клик по CSS селектору
- `type_text` - ввод текста
- `find_element_by_text` - поиск элемента по тексту

**Batch операции:**
- `select_multiple_elements` - выбор нескольких элементов (чекбоксы)

**Утилиты:**
- `wait` - ожидание (для загрузки динамического контента)
- `get_element_count` - подсчет элементов для верификации

**Мета:**
- `ask_user_confirmation` - запрос подтверждения
- `report_completion` - отчет о завершении задачи

### Ключевые технологии

**Почему Go:**
- Отличная производительность
- Простая компиляция в один исполняемый файл
- Сильная типизация предотвращает ошибки
- Хорошая поддержка concurrency (для будущих расширений)

**Почему Playwright:**
- Лучшая поддержка современных веб-приложений
- Автоматическое ожидание элементов
- Persistent browser sessions из коробки
- Стабильная работа с динамическими страницами (SPA)

**Почему Claude (Anthropic):**
- Длинный контекст (200K токенов)
- Отлично следует инструкциям для сложных задач
- Нативная поддержка tool calling
- Sonnet 4 - оптимальное соотношение скорости и качества

### Управление контекстом

Агент оптимизирует использование токенов:

1. **Извлечение только видимого текста** (до 3000 символов)
   ```javascript
   text = document.body.innerText // не HTML
   if (len(text) > 3000) { text = text[:3000] }
   ```

2. **Фильтрация интерактивных элементов**
   - Только видимые элементы (не hidden)
   - Только с ненулевыми размерами
   - Максимум 50 элементов для `get_interactive_elements`
   - Максимум 30 элементов для `get_visual_elements` (Set-of-Mark)

3. **Set-of-Mark Prompting**
   - Визуальные метки с ID на элементах
   - Вместо сложных CSS селекторов: простые числовые ID
   - Лимит видимых на экране элементов

4. **Сброс контекста между задачами**
   - Каждая новая задача начинается с чистого контекста
   - История прошлых задач не сохраняется

### Security Layer

Перед деструктивными действиями агент:
1. Обнаруживает потенциально опасное действие (удаление, оплата, отправка)
2. Использует инструмент `ask_user_confirmation`
3. Запрашивает явное подтверждение у пользователя
4. Выполняет действие только после подтверждения

**Примеры деструктивных действий:**
- Удаление писем/файлов
- Оплата заказов
- Отправка сообщений
- Изменение важных настроек

### Обработка ошибок

Агент адаптируется при ошибках:
- **Элемент не найден** → пробует альтернативные селекторы или подходы
- **Таймаут загрузки** → повторяет попытку или использует wait
- **Неверный контекст** → проверяет URL и переходит в нужный раздел
- **API ошибка** → завершение с сообщением об ошибке
- **Максимум 30 итераций** на задачу для предотвращения зацикливания

### Chain of Thought Reasoning

Агент использует структурированное мышление:

```
GOAL: [Переосмысливает изначальную цель]
OBSERVATION: [Анализирует что видит на странице]
THOUGHT: [Размышляет над ситуацией]
PLAN: [Планирует следующие 2-3 шага]
RISK: [Выявляет потенциальные риски]
ACTION: [Вызов инструментов]
```

Это сокращает количество бессмысленных действий и помогает агенту не забывать изначальную цель.

### Set-of-Mark Prompting (SoM)

Инновационный подход к взаимодействию с элементами:

1. Агент вызывает `get_visual_elements`
2. На странице появляются красные метки с номерами (1, 2, 3, ...)
3. Агент получает список: "ID 5 - кнопка Delete, ID 7 - чекбокс письма"
4. Агент кликает точно: `click_element_by_id` с element_id=7

**Преимущества:**
- Точность кликов увеличена (нет ошибок с nth-child, классами)
- Агент "видит" визуальные метки в браузере
- Лимит 30 видимых элементов на экране
- Нет путаницы с похожими элементами

## Примеры работы

### Удаление спама из Gmail

```
> Прочитай последние 5 писем в разделе спаме Gmail и удали их

🤔 Thinking (iteration 1/30)...
GOAL: Удалить 5 писем из спама Gmail
OBSERVATION: Начало работы
PLAN: 1) Перейти в Gmail 2) Открыть папку Spam 3) Выбрать 5 писем

🔧 Using tool: navigate_to
✓ Navigated to https://mail.google.com

🤔 Thinking (iteration 2/30)...
OBSERVATION: Я на странице Gmail, вижу входящие письма
THOUGHT: Нужно перейти в раздел Spam

🔧 Using tool: get_visual_elements
✓ Added 28 visual markers. Element ID 12 is "Spam" folder link

🔧 Using tool: click_element_by_id (element_id: 12)
✓ Clicked element ID 12

🤔 Thinking (iteration 3/30)...
🔧 Using tool: get_current_url
✓ Current URL: https://mail.google.com/mail/u/0/#spam

OBSERVATION: Я в папке Spam, вижу список писем
PLAN: Выбрать чекбоксы первых 5 писем, затем удалить

🔧 Using tool: get_visual_elements
✓ Added 30 markers. IDs 3-7 are checkboxes for emails

🔧 Using tool: select_multiple_elements (selector_pattern: checkbox, count: 5)
✓ Selected 5 checkboxes

🔧 Using tool: get_visual_elements
✓ Element ID 15 is "Delete forever" button

⚠️  CONFIRMATION REQUIRED
Action: Delete 5 emails from Spam folder
Details: Will permanently delete 5 spam emails
Do you want to proceed? (yes/no): yes

🔧 Using tool: click_element_by_id (element_id: 15)
✓ Clicked element ID 15

🔧 Using tool: wait (2000ms)
🔧 Using tool: get_element_count
✓ Verified: emails were deleted

📋 Task Summary: Successfully deleted 5 spam emails from Gmail
✅ Task completed in 7 iterations!
```

## Команды CLI

```
/restart - Закрыть браузер и начать заново (с чистым профилем)
exit - Выход из программы
```

## Требования

- Go 1.25+
- Windows/Linux/macOS
- Anthropic API ключ
- ~250MB для браузера Chromium или ~300MB для Firefox

## Решение проблем

### Браузер не открывается

```bash
# Переустановите Playwright браузер
go run github.com/playwright-community/playwright-go/cmd/playwright@latest install --with-deps chromium
```

### Ошибка API ключа

Проверьте, что переменная окружения установлена:
```bash
# Linux/macOS
echo $ANTHROPIC_API_KEY

# Windows CMD
echo %ANTHROPIC_API_KEY%

# Windows PowerShell
echo $env:ANTHROPIC_API_KEY
```

### Агент не находит элемент

- Убедитесь, что страница полностью загружена
- Попробуйте использовать `get_visual_elements` вместо `get_interactive_elements`
- Агент попробует альтернативные способы поиска
- Проверьте, что элемент видим (не hidden)

### Таймауты при загрузке

Увеличьте таймауты в `browser/browser.go`:
```go
Timeout: playwright.Float(30000), // 30 секунд вместо 10
```

### Gmail требует верификацию

При первом запуске войдите вручную в браузере, профиль сохранится.

## Ограничения

- Не работает с CAPTCHA (требует ручного ввода)
- OAuth требует ручного входа при первом запуске
- Работает с одной вкладкой
- Максимум 30 итераций на задачу
- Загрузка/скачивание файлов не реализованы

## Дальнейшее развитие

Потенциальные улучшения:

- [ ] Full Vision API - передача скриншотов в Claude для визуального анализа
- [ ] Система Sub-Goals - разбивка сложных задач на этапы
- [ ] Улучшенная верификация - проверка результатов после каждого действия
- [ ] Специализированные агенты (EmailAgent, ShoppingAgent)
- [ ] Кэширование элементов и стратегий
- [ ] Retry механизм с альтернативными подходами
- [ ] Поддержка множественных вкладок


## Технические детали

### Цикл работы агента

```go
func (a *Agent) Execute(task string) error {
    a.conversationHistory = []anthropic.MessageParam{}
    a.currentTaskGoal = task

    for iteration := 1; iteration <= 30; iteration++ {
        response := a.callClaude(task)

        if response.StopReason == "end_turn" {
            break // Задача завершена
        }

        for _, toolUse := range response.ToolUses {
            result := a.executeTool(toolUse)
            a.conversationHistory.append(result)
        }
    }
}
```

### Пример определения инструмента

```go
{
    Name: "click_element_by_id",
    Description: "Click an element using its Set-of-Mark ID (get from get_visual_elements)",
    InputSchema: map[string]interface{}{
        "type": "object",
        "properties": map[string]interface{}{
            "element_id": map[string]interface{}{
                "type": "integer",
                "description": "The numeric ID from get_visual_elements",
            },
        },
        "required": []string{"element_id"},
    },
}
```

### Set-of-Mark реализация

```go
func (bm *BrowserManager) GetInteractiveElementsWithScreenshot() ([]Element, error) {
    elements := bm.page.QuerySelectorAll("button, a, input, select, ...")

    for i, element := range elements {
        // Добавляем красную метку с номером
        bm.page.Evaluate(`
            const marker = document.createElement('div');
            marker.textContent = '${i+1}';
            marker.style = 'position: absolute; background: red; color: white;';
            element.parentNode.insertBefore(marker, element);
        `)

        elements[i].ID = i + 1
    }

    return elements[:30] // Лимит 30 элементов
}
```

## Архитектурные решения

### Без предзаготовок

Проект демонстрирует, что современные LLM могут быть полностью автономными агентами для веб-автоматизации **без необходимости писать специфичный код для каждой задачи**.

**Что НЕ используется:**
- ❌ Hardcoded селекторы (`button#login-submit`)
- ❌ Предопределенные последовательности действий
- ❌ Специфичные инструкции для Gmail/Yandex
- ❌ Готовые сценарии для типичных задач

**Что используется:**
- ✅ Динамическое обнаружение элементов
- ✅ Общие инструкции и принципы
- ✅ Адаптивное планирование
- ✅ Анализ контекста и ошибок

### Ключ к успеху

1. **Правильная архитектура tool calling** - дать агенту нужные инструменты
2. **Эффективное управление контекстом** - не перегружать API
3. **Структурированное мышление** - Chain of Thought для осознанных решений
4. **Vision-based подход** - Set-of-Mark для точного взаимодействия
5. **Security layer** - защита от нежелательных действий

## Лицензия

MIT

## Автор

Реализация для тестового задания AI Agent

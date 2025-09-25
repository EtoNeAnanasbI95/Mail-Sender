# Mail Templates Sender

Простая консольная утилита на Go для отправки всех HTML шаблонов на две почты для тестирования.

## Возможности

- 🔍 Автоматический поиск всех HTML файлов в проекте (рекурсивно)
- 📧 Отправка каждого шаблона на указанные почты
- 🏷️ Автоматическое определение шаблона из пути файла
- 📊 Подробная информация о процессе отправки
- ⚡ Пауза между отправками для избежания блокировки SMTP

## Установка

1. Убедитесь, что у вас установлен Go 1.25+
2. Склонируйте или скачайте проект
3. Установите зависимости:
```bash
go mod tidy
```

## Настройка

1. Скопируйте файл `config.example.yml` в `~/.config/mail-sender/config.yml`:
```bash
cp config.example.yml ~/.config/mail-sender/config.yml
```

2. Отредактируйте `.env` файл, указав ваши настройки:

### Для Mail:
```yml
smtp:
  host: smtp.mail.ru
  port: 587
  username: bebebe@mail.ru
  password: super_secret_mail_app_password # Используйте App Password, не обычный пароль!

sender:
  email: bebebe@mail.ru
  name: Mail Templates Tester
```

## Использование

Просто запустите утилиту:
```bash
go build -o MailSender main.go
./MailSender --email human.mail.to@mail.ru
```

Утилита автоматически:
- Найдет все HTML файлы в проекте
- Отправит каждый файл на указанные две почты
- Покажет прогресс и результаты

* Список адресатов можно перечислять до бесконечности через flag параметры. Например:
```shell
./MailSender --email bebebebe@mail.ru --email not.bebebe@mail.ru
```
* А файлики с шаблонами писем можно прокидывать через `--template` flag. Например:
```shell
./MailSender --template ./path/to/template.html --email --email bebebe@mail.ru
```



## Пример вывода

```
🚀 Запуск отправки HTML шаблонов...
📧 Отправляем на: test1@example.com, test2@example.com
📤 От: Mail Templates Tester <your-email@gmail.com>

📁 Найдено 35 HTML файлов:
  - koala-music/password-recovery.html
  - koala-music/release-accepted.html
  - pulse/password-recovery.html
  ...

[1/35] 📤 Отправляем password-recovery.html... ✅ Успешно
[2/35] 📤 Отправляем release-accepted.html... ✅ Успешно
...

🎉 Готово! Успешно отправлено 35 из 35 файлов
```

## Устранение неполадок

### Ошибка аутентификации
- Убедитесь, что используете App Password
- Проверьте правильность SMTP настроек

### Блокировка SMTP
- Проверьте лимиты вашего SMTP провайдера

### Файлы не найдены
- Убедитесь, что HTML файлы находятся в поддиректориях
- Проверьте права доступа к файлам

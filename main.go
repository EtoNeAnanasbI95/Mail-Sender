package main

import (
	"flag"
	"fmt"
	"io/fs"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/gomail.v2"
	"gopkg.in/yaml.v3"
)

type StringSlice []string

func (s *StringSlice) String() string {
	return strings.Join(*s, ", ")
}

func (s *StringSlice) Set(value string) error {
	*s = append(*s, value)
	return nil
}

type EmailConfig struct {
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	FromEmail    string
	FromName     string
	ToEmails     []string
}

type Config struct {
	SMTP struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		Username string `yaml:"username"`
		Password string `yaml:"password"`
	} `yaml:"smtp"`
	Sender struct {
		Email string `yaml:"email"`
		Name  string `yaml:"name"`
	} `yaml:"sender"`
}

func main() {
	var templateFile = flag.String("template", "", "Путь к конкретному HTML файлу для отправки")
	var help = flag.Bool("help", false, "Показать справку")
	var toEmails StringSlice
	flag.Var(&toEmails, "email", "Email адрес получателя (можно указать несколько раз)")
	flag.Parse()

	if *help {
		showHelp()
		return
	}

	config, err := loadConfig()
	if err != nil {
		log.Fatalf("❌ Ошибка загрузки конфигурации: %v", err)
	}

	config.ToEmails = toEmails

	if config.SMTPUsername == "" || config.SMTPPassword == "" || config.FromEmail == "" {
		log.Fatal("❌ Ошибка: Необходимо указать SMTP_USERNAME, SMTP_PASSWORD и FROM_EMAIL в конфигурационном файле")
	}

	if len(config.ToEmails) == 0 {
		log.Fatal("❌ Ошибка: Необходимо указать хотя бы один email адрес через флаг --email")
	}

	fmt.Println("🚀 Запуск отправки HTML шаблонов...")
	fmt.Printf("📧 Отправляем на: %s\n", strings.Join(config.ToEmails, ", "))
	fmt.Printf("📤 От: %s <%s>\n", config.FromName, config.FromEmail)
	fmt.Println()

	var htmlFiles []string

	if *templateFile != "" {
		if _, err := os.Stat(*templateFile); os.IsNotExist(err) {
			log.Fatalf("❌ Файл не найден: %s", *templateFile)
		}

		if !strings.HasSuffix(strings.ToLower(*templateFile), ".html") {
			log.Fatalf("❌ Указанный файл не является HTML: %s", *templateFile)
		}

		htmlFiles = []string{*templateFile}
		fmt.Printf("📄 Отправляем конкретный файл: %s\n", *templateFile)
	} else {
		var err error
		htmlFiles, err = findHTMLFiles(".")
		if err != nil {
			log.Fatalf("❌ Ошибка поиска HTML файлов: %v", err)
		}

		if len(htmlFiles) == 0 {
			log.Fatal("❌ HTML файлы не найдены")
		}
	}

	fmt.Printf("📁 Найдено %d HTML файлов:\n", len(htmlFiles))
	for _, file := range htmlFiles {
		fmt.Printf("  - %s\n", file)
	}
	fmt.Println()

	successCount := 0
	for i, file := range htmlFiles {
		fmt.Printf("[%d/%d] 📤 Отправляем %s... ", i+1, len(htmlFiles), filepath.Base(file))

		if err := sendHTMLFile(config, file); err != nil {
			fmt.Printf("❌ Ошибка: %v\n", err)
		} else {
			fmt.Println("✅ Успешно")
			successCount++
		}

		time.Sleep(1 * time.Second)
	}

	fmt.Println()
	fmt.Printf("🎉 Готово! Успешно отправлено %d из %d файлов\n", successCount, len(htmlFiles))
}

func findHTMLFiles(rootDir string) ([]string, error) {
	var htmlFiles []string

	fmt.Printf("🔍 Ищем HTML файлы в директории: %s\n", rootDir)

	err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			fmt.Printf("⚠️ Ошибка при обходе %s: %v\n", path, err)
			return err
		}

		if strings.HasPrefix(d.Name(), ".") && d.Name() != "." {
			if d.IsDir() {
				fmt.Printf("⏭️ Пропускаем скрытую директорию: %s\n", path)
				return filepath.SkipDir
			}
			return nil
		}

		if !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ".html") {
			fmt.Printf("✅ Найден HTML файл: %s\n", path)
			htmlFiles = append(htmlFiles, path)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("ошибка при обходе директории: %v", err)
	}

	fmt.Printf("📊 Всего найдено HTML файлов: %d\n", len(htmlFiles))
	return htmlFiles, nil
}

func sendHTMLFile(config EmailConfig, filePath string) error {
	htmlContent, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("не удалось прочитать файл: %v", err)
	}

	dir := filepath.Dir(filePath)
	fileName := filepath.Base(filePath)
	brandName := filepath.Base(dir)

	subject := fmt.Sprintf("Тест шаблона: %s - %s", brandName, strings.TrimSuffix(fileName, ".html"))

	m := gomail.NewMessage()
	m.SetHeader("From", fmt.Sprintf("%s <%s>", config.FromName, config.FromEmail))
	m.SetHeader("To", config.ToEmails...)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", string(htmlContent))

	info := fmt.Sprintf(`
	<div style="background: #f0f0f0; padding: 10px; margin: 10px 0; border-left: 4px solid #007cba; font-family: monospace; font-size: 12px;">
		<strong>Информация о шаблоне:</strong><br>
		Файл: %s<br>
		Бренд: %s<br>
		Путь: %s<br>
		Отправлено: %s
	</div>
	`, fileName, brandName, filePath, time.Now().Format("2006-01-02 15:04:05"))

	modifiedHTML := strings.Replace(string(htmlContent), "<body", info+"<body", 1)
	m.SetBody("text/html", modifiedHTML)

	d := gomail.NewDialer(config.SMTPHost, config.SMTPPort, config.SMTPUsername, config.SMTPPassword)

	return d.DialAndSend(m)
}

func loadConfig() (EmailConfig, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return EmailConfig{}, fmt.Errorf("не удалось получить домашнюю директорию: %v", err)
	}

	configPath := filepath.Join(homeDir, ".config", "mail-sender", "config.yml")

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return EmailConfig{}, fmt.Errorf("конфигурационный файл не найден: %s", configPath)
	}

	data, err := ioutil.ReadFile(configPath)
	if err != nil {
		return EmailConfig{}, fmt.Errorf("ошибка чтения конфигурационного файла: %v", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return EmailConfig{}, fmt.Errorf("ошибка парсинга YAML: %v", err)
	}

	emailConfig := EmailConfig{
		SMTPHost:     config.SMTP.Host,
		SMTPPort:     config.SMTP.Port,
		SMTPUsername: config.SMTP.Username,
		SMTPPassword: config.SMTP.Password,
		FromEmail:    config.Sender.Email,
		FromName:     config.Sender.Name,
		ToEmails:     []string{},
	}

	return emailConfig, nil
}

func showHelp() {
	fmt.Println("📧 Mail Templates Sender")
	fmt.Println("Утилита для отправки HTML шаблонов на email")
	fmt.Println()
	fmt.Println("Использование:")
	fmt.Println("  mail-sender --email user1@example.com --email user2@example.com")
	fmt.Println("  mail-sender --template file.html --email user@example.com")
	fmt.Println("  mail-sender --help")
	fmt.Println()
	fmt.Println("Флаги:")
	fmt.Println("  --email EMAIL     Email адрес получателя (можно указать несколько раз)")
	fmt.Println("  --template FILE   Путь к конкретному HTML файлу для отправки")
	fmt.Println("  --help            Показать эту справку")
	fmt.Println()
	fmt.Println("Конфигурация:")
	fmt.Println("  Настройки SMTP хранятся в файле ~/.config/mail-sender/config.yml")
	fmt.Println("  В конфиге должны быть указаны: smtp.host, smtp.port, smtp.username, smtp.password, sender.email, sender.name")
}

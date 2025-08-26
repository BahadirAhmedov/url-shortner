package config

import (
	"fmt"
	"log"
	"os"
	"time"
	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

// Объект конфига - он будет полностью соответствовать .yaml файлу
// env-default:"development" - значение по умолчаниюл, если у нас в конфиге по какой-тот причине этот -
// парметер (env: "local") будет не указанл, то здесь какое-то значение установится по дефолту
// env-required:"true" - если мы хотим чтобы если мы вдруг забыли установить какой-то параметер -
// чтоб преложение не запустилось
type Config struct {	
	Env string `yaml:"env" env-default:"local"`
	StoragePath string `yaml:"storage_path" env-required:"true"`
	HTTPServer `yaml:"http-server"`
} 

type HTTPServer struct{
	Address string `yaml:"address" env-default:"localhost:8080"`
	Timeout time.Duration `yaml:"timeout" env-default:"4s"`
	IdleTimeout time.Duration `yaml:"idle_timeout" env-default:"60s"`
	User string `yaml:"user" env-required:"true"` 
	Password string `yaml:"password" env-required:"true" env:"HTTP_SERVER_PASSWORD"`
}


// Функция которая прочитает файл с конфигом и создаст и заполнит объект конфиг
// MustLoad - здесь мы используем приставку Must потому что обычно по соглашению -
// используется в тех случаях когда функция вместо возврата ошибки будет паниковать -
// так делать стоит в редких случаях и инициализация конфига тот самый случай, потому что -
// приложение в этот момент только запускается, и его не страшно уронить
	// Даже еще логер не инициализирован что еще с ошибкой делать кроме как упасть не понятно 


func MustLoad() (*Config) {
	err := godotenv.Load("../../local.env")
	if err != nil {
		fmt.Println(err)
		log.Fatal("unable to load .env file values")		
	}

	configPath := os.Getenv("CONFIG_PATH")
	fmt.Println(configPath)

	if configPath == "" {
		log.Fatal("CONFIG_PATH is not set")
	}
	
	// check if file exists
	if _, err :=  os.Stat(configPath); os.IsNotExist(err){
		log.Fatalf("config file does not exist: %s", configPath)
	}

	var cfg Config
	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil{
		log.Fatalf("cannot read config: %s", err)
	}

	return &cfg
}



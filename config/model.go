package config

type Config struct{
	Port string
	RedisConfig RedisConfig
	MySqlConfig MySqlConfig
	MailerConfig MailerConfig
}

type RedisConfig struct{
	Port int
    User string
    Password string
    Dabatabase int
	Host string
}

type MySqlConfig struct{
	Port int
    User string
    Password string
    Dabatabase string
	Host string
}

type MailerConfig struct{
	SMTPServer   string
	Port         string
	SenderEmail  string
	SenderPass   string
}



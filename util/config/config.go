package config

import (
	"fmt"
	"io/ioutil"
	"os"
	"encoding/json"
)

type Config struct{
	User string
	Password string
	Dbname string
	Sqlhost string
	Sqlport string
	Webserver string
	Webport string
	Sessionkey string
}

var Cfg *Config
var Fullurl string

func LoadConfig()*Config{
	raw, err := ioutil.ReadFile("config/config.json")
	if err != nil{
		fmt.Println(err.Error())
	}
	configuration := Config{}
	err = json.Unmarshal(raw, &configuration)
	// The DB password is not stored in config.json; supply it via the
	// GOVWA_DB_PASSWORD environment variable. The previously committed value
	// remains in git history and must be rotated.
	if pw, ok := os.LookupEnv("GOVWA_DB_PASSWORD"); ok {
		configuration.Password = pw
	}
	return &configuration
}

func init(){
	Cfg = LoadConfig()
	url := fmt.Sprintf("%s:%s/",Cfg.Webserver,Cfg.Webport)
	Fullurl = url
}

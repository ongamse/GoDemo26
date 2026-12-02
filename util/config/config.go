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

// Names of the environment variables that supply the lab credentials at
// runtime. No credential or credential hash is committed to the source.
const (
	EnvAdminPassword = "GOVWA_ADMIN_PASSWORD"
	EnvUser1Password = "GOVWA_USER1_PASSWORD"
	EnvCSAOTP        = "GOVWA_CSA_OTP"
)

// RequiredEnv returns the value of the named environment variable, or an
// error when it is unset or empty so callers can fail closed.
func RequiredEnv(name string) (string, error) {
	v, ok := os.LookupEnv(name)
	if !ok || v == "" {
		return "", fmt.Errorf("environment variable %s is not set", name)
	}
	return v, nil
}

func init(){
	Cfg = LoadConfig()
	url := fmt.Sprintf("%s:%s/",Cfg.Webserver,Cfg.Webport)
	Fullurl = url
}

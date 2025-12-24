package core

import (
	"blogx_service/config"
	"blogx_service/flags"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

var confPath = "settings.yaml"

type System struct {
	IP   string `yaml:"ip"`
	Port string `yaml:"port"`
}

type Config struct {
	System System `yaml:"system"`
}

func ReadConfig() (c *config.Config) {
	byteData, err := os.ReadFile(flags.FlagOptions.File)
	if err != nil {
		panic(err)
	}
	c = new(config.Config)
	err = yaml.Unmarshal(byteData, c)
	if err != nil {
		panic(fmt.Sprintf("yaml 配置文件格式错误%s", err))
	}
	fmt.Println("读取配置文件 %s 成功", flags.FlagOptions.File)
	return
}

package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	GaussConf GaussConf
}

type GaussConf struct {
	Host   string
	Port   int
	User   string
	Pass   string
	DBName string
	DSN    string
}

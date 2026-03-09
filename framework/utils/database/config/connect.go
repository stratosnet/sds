package config

import (
	"reflect"
	"strconv"
	"strings"

	"github.com/stratosnet/sds/framework/utils"
)

// Connect config
type Connect struct {
	Dns     string `toml:"dns"`
	Driver  string `toml:"driver"`
	Host    string `toml:"host"`
	Port    uint16 `toml:"port"`
	User    string `toml:"user"`
	Pass    string `toml:"pass"`
	DbName  string `toml:"db_name"`
	Debug   bool   `toml:"debug"`
	LogFile string `toml:"log_file"`
}

func (c *Connect) DNS() string {
	var dns string
	if c.Driver == "mysql" {
		if c.Dns == "" {
			dns = "$user:$pass@tcp($host:$port)/$dbName?charset=utf8"
			dns = strings.ReplaceAll(dns, "$user", c.User)
			dns = strings.ReplaceAll(dns, "$pass", c.Pass)
			dns = strings.ReplaceAll(dns, "$host", c.Host)
			dns = strings.ReplaceAll(dns, "$port", strconv.FormatUint(uint64(c.Port), 10))
			dns = strings.ReplaceAll(dns, "$dbName", c.DbName)
		} else {
			dns = c.Dns
		}
	} else if c.Driver == "sqlite" {
		dns = c.Dns
	}
	return dns
}

func (c *Connect) LoadConfFromYaml(yamlFile string) {
	err := utils.LoadYamlConfig(c, yamlFile)
	if err != nil {
		utils.ErrorLog("Error loading database config from YAML", err)
	}
}

func (c *Connect) LoadConfFromToml(tomlFile string) {
	err := utils.LoadTomlConfig(c, tomlFile)
	if err != nil {
		utils.ErrorLog("Error loading database config from TOML", err)
	}
}

func (c *Connect) LoadConfFromMap(conf map[any]any) {

	config := make(map[string]any)
	for k, v := range conf {
		config[k.(string)] = v
	}

	fields := reflect.TypeOf(c).Elem()
	values := reflect.ValueOf(c)
	for i := range fields.NumField() {
		field := fields.Field(i)
		index := utils.LcFirst(field.Name)
		value, ok := config[index]
		if ok {
			values.Elem().FieldByName(field.Name).Set(reflect.ValueOf(value).Convert(field.Type))
		}
	}
}

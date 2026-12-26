package config

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

var (
	once   sync.Once
	config Config
)

type Config struct {
	Logger struct {
		Level   string `json:"level"`
		Handler string `json:"handler"`
	} `json:"logger"`
	Servers struct {
		API  string `json:"api"`
		Game string `json:"game"`
	} `json:"servers"`
	Settings struct {
		AssetDeliveryURL string `json:"assetDeliveryURL"`
		SyncServerIP     string `json:"syncServerIP"`
		SyncServerPort   int    `json:"syncServerPort"`
		BroChat          bool   `json:"brochat"`
		Winter           bool   `json:"winter"`
	} `json:"settings"`
	Storage struct {
		Blob struct {
			URL      string `json:"url"`
			Download bool   `json:"download"`
		} `json:"blob"`
		Databases struct {
			Core string `json:"core"`
			Blob string `json:"blob"`
		} `json:"databases"`
		Explorer bool `json:"explorer"`
	} `json:"storage"`
	Python struct {
		Venv string `json:"venv"`
	} `json:"python"`
	Secure  Secure `json:"secure,omitzero"`
	Version string `json:"-"`
}

type Secure struct {
	Auth struct {
		Username string `json:"username"`
		Password string `json:"password"`
	} `json:"auth"`
	Session struct {
		Key    string `json:"key"`
		Secure bool   `json:"secure"`
	} `json:"session"`
}

func (cfg Config) MarshalJSON() ([]byte, error) {
	type alias Config
	shadow := alias(cfg)
	shadow.Secure = Secure{}
	return json.Marshal(shadow)
}

func Get() Config {
	once.Do(func() {
		configPath := os.Getenv("CONFIG_PATH")
		if configPath == "" {
			configPath = "config.json"
		}

		data, err := os.ReadFile(configPath)
		if err == nil {
			err = json.Unmarshal(data, &config)
		}
		if err != nil {
			fmt.Printf("unable to read %s: %v\n", configPath, err)
			fmt.Scanln()
			os.Exit(1)
		}
	})

	return config
}

func SetVersion(v string) {
	config.Version = v
}

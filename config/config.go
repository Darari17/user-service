package config

import (
	"os"
	"user-service/common/util"

	"github.com/sirupsen/logrus"
	_ "github.com/spf13/viper/remote"
)

var Config AppConfig

type AppConfig struct {
	Port                  int      `json:"port"`
	AppName               string   `json:"appName"`
	AppEnv                string   `json:"appEnv"`
	SignatureKey          string   `json:"signatureKey"`
	Database              Database `json:"database"`
	RateLimiterMaxRequest float64  `json:"rateLimiterMaxRequest"`
	RateLimiterTimeSecond int      `json:"rateLimiterTimeSecond"`
	JwtSecretKey          string   `json:"jwtSecretKey"`
	JwtExpirationTime     int      `json:"jwtExpirationTime"`
}

type Database struct {
	Host                  string `json:"host"`
	Port                  int    `json:"port"`
	Name                  string `json:"name"`
	Username              string `json:"username"`
	Password              string `json:"password"`
	MaxOpenConnections    int    `json:"maxOpenConnections"`
	MaxLifeTimeConnection int    `json:"maxLifeTimeConnection"`
	MaxIdleConnections    int    `json:"maxIdleConnections"`
	MaxIdleTime           int    `json:"maxIdleTime"`
}

// Init digunakan untuk menginisialisasi konfigurasi aplikasi.
// Fungsi ini akan mencoba membaca konfigurasi dari file lokal "config.json" terlebih dahulu.
// Jika file lokal tidak ditemukan atau gagal dibaca, maka akan mencoba membaca
// konfigurasi dari Consul (remote configuration store) menggunakan environment variable.
func Init() {
	// Mencoba memuat konfigurasi dari file lokal "config.json" di direktori saat ini (".")
	err := util.BindFromJSON(&Config, "config.json", ".")
	if err != nil {
		// Jika gagal membaca dari file lokal, tulis log informasi penyebab error
		logrus.Infof("failed to bind config: %v", err)

		// Lalu mencoba membaca konfigurasi dari Consul
		// dengan mengambil endpoint dan key dari environment variable:
		// - CONSUL_HTTP_URL → alamat server Consul
		// - CONSUL_HTTP_KEY → path key konfigurasi di Consul
		err = util.BindFromConsul(&Config, os.Getenv("CONSUL_HTTP_URL"), os.Getenv("CONSUL_HTTP_KEY"))
		if err != nil {
			// Jika pembacaan dari Consul juga gagal, hentikan aplikasi dengan panic
			// karena konfigurasi tidak dapat dimuat sama sekali
			panic(err)
		}
	}
}

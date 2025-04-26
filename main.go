package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"rtspBarcodeQrcodeReader/utils"
	"strings"
	"sync"
	"time"
)

type Config struct {
	ServerIp   string
	ServerPort int
	Cameras    []struct {
		Ip        string `json:"ip"`
		Port      int    `json:"port"`
		OnvifPort int    `json:"onvifPort"`
		Username  string `json:"username"`
		Password  string `json:"password"`
		Stream    string `json:"stream"`
	} `json:"camera"`
}

var (
	info        *log.Logger
	warn        *log.Logger
	error       *log.Logger
	debug       *log.Logger
	config      *Config
	camIPLookup map[string]string // IP -> stream URL mapping
)

func NewLog() {
	logFile, err := os.OpenFile("appLogs.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		log.Fatal(err)
	}

	info = log.New(logFile, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	warn = log.New(logFile, "WARNING: ", log.Ldate|log.Ltime|log.Lshortfile)
	error = log.New(logFile, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
	debug = log.New(logFile, "DEBUG: ", log.Ldate|log.Ltime|log.Lshortfile)
}

func LoadConfig(filePath string) *Config {
	var config Config
	data, err := os.ReadFile(filePath)
	if err != nil {
		error.Printf("Error reading config file: %v", err)
		return nil
	}

	if err := json.Unmarshal(data, &config); err != nil {
		error.Printf("Error parsing config file: %v", err)
		return nil
	}

	return &config
}

func startHTTPServer(callback func(sourceIP string, body []byte)) {
	http.HandleFunc("/notifications", func(w http.ResponseWriter, r *http.Request) {
		remoteAddr := r.RemoteAddr
		ip, _, err := net.SplitHostPort(remoteAddr)
		if err != nil {
			error.Printf("Error parsing remote address: %v", err)
			ip = remoteAddr
		}

		info.Printf("Received notification from IP: %s", ip)

		body, err := io.ReadAll(r.Body)
		if err != nil {
			error.Printf("Error reading body: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		callback(ip, body)
		w.WriteHeader(http.StatusOK)
	})

	go func() {
		addr := fmt.Sprintf(":%d", config.ServerPort)
		info.Printf("Starting HTTP server at %s", addr)
		if err := http.ListenAndServe(addr, nil); err != nil {
			error.Fatalf("Failed to start HTTP server: %v", err)
		}
	}()
}

func main() {
	NewLog()
	config = LoadConfig("config.json")
	if config == nil {
		error.Println("Failed to load configuration.")
		return
	}
	info.Println("Configuration loaded successfully.")

	camIPLookup = make(map[string]string)
	for _, camera := range config.Cameras {
		streamURL := fmt.Sprintf("rtsp://%s:%s@%s:%d/%s",
			camera.Username, camera.Password, camera.Ip, camera.Port, strings.TrimPrefix(camera.Stream, "/"))
		camIPLookup[camera.Ip] = streamURL

		info.Printf("Camera IP: %s, Stream URL: %s", camera.Ip, streamURL)
	}

	startHTTPServer(func(sourceIP string, body []byte) {
		streamURL, exists := camIPLookup[sourceIP]
		if !exists {
			warn.Printf("Received event from unknown camera IP: %s", sourceIP)
			return
		}

		info.Printf("Motion detected from %s. Starting QR/Barcode scan...", sourceIP)

		go func() {
			reader := utils.NewBarcodeReader(streamURL, info)

			// Timer to stop scanning after 10 seconds
			stop := make(chan bool)
			go func() {
				time.Sleep(10 * time.Second)
				stop <- true
			}()

			err := reader.StartScanningWithTimeout(func(data string) {
				info.Printf("Barcode/QR Detected from %s: %s", sourceIP, data)
			}, stop)

			if err != nil {
				error.Printf("Error scanning for camera %s: %v", sourceIP, err)
			}
		}()
	})

	time.Sleep(2 * time.Second) // Make sure server is ready

	var wg sync.WaitGroup
	for _, cam := range config.Cameras {
		camera := utils.Onvif{
			Ip:       cam.Ip,
			Port:     cam.OnvifPort,
			Username: cam.Username,
			Password: cam.Password,
		}

		wg.Add(1)
		go func(c utils.Onvif) {
			defer wg.Done()
			err := c.SubscribeEvent(info, fmt.Sprintf("http://%s:%d", config.ServerIp, config.ServerPort))
			if err != nil {
				error.Printf("Failed to subscribe camera %s: %v", c.Ip, err)
			}
		}(camera)
	}

	wg.Wait()
	select {} // Block forever
}

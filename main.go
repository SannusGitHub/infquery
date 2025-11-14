package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func fileExists(filename string) bool {
	_, err := os.Stat(filename)
	return !os.IsNotExist(err)
}

func getAvailableFileName(baseFilename string) string {
	baseFilename = baseFilename + ".txt"
	if !fileExists(baseFilename) {
		return baseFilename
	}

	for i := 2; ; i++ {
		filename := fmt.Sprintf("result%d.txt", i)
		if !fileExists(filename) {
			return filename
		}
	}
}

func saveToFile(filename, content string) error {
	file, err := os.OpenFile(filename, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	_, err = file.WriteString(content)
	if err != nil {
		return fmt.Errorf("failed to write to file: %w", err)
	}

	fmt.Printf("Saved in %s\n", filename)

	return nil
}

func requestFullname(fullname string) {
	type Location struct {
		Street struct {
			Number interface{} `json:"number"`
			Name   string      `json:"name"`
		} `json:"street"`
		City     string      `json:"city"`
		Postcode interface{} `json:"postcode"`
	}

	type User struct {
		Name struct {
			First string `json:"first"`
			Last  string `json:"last"`
		} `json:"name"`
		Location Location `json:"location"`
		Phone    string   `json:"phone"`
	}

	nameParts := strings.SplitN(fullname, " ", 2)
	firstName := nameParts[0]
	lastName := nameParts[1]

	_, responseBody := httpGet("https://randomuser.me/api/")

	var userResponse struct {
		Results []User `json:"results"`
	}

	err := json.Unmarshal([]byte(responseBody), &userResponse)
	if err != nil {
		fmt.Println("Error decoding JSON:", err)
		return
	}

	user := userResponse.Results[0]
	address := fmt.Sprintf("%v %s, %s, %v", user.Location.Street.Number, user.Location.Street.Name, user.Location.City, user.Location.Postcode)

	content := fmt.Sprintf("First name: %s\nLast name: %s\nAddress: %s\nNumber: +%s\n",
		firstName, lastName, address, user.Phone)
	fmt.Println(content)

	fileName := getAvailableFileName("result")
	writeErr := saveToFile(fileName, content)
	if writeErr != nil {
		fmt.Println("error saving file:", writeErr)
	}
}

func requestIp(ip string) {
	type IPInfoStruct struct {
		IPAddress string  `json:"ip_address"`
		City      string  `json:"city"`
		Region    string  `json:"regionName"`
		Country   string  `json:"country"`
		ISP       string  `json:"isp"`
		Latitude  float32 `json:"lat"`
		Longitude float32 `json:"lon"`
	}

	// just in case convert a private ip to your own
	if ip == "0.0.0.0" || ip == "127.0.0.1" {
		status, body := httpGet("https://api.ipify.org?format=text")
		if status == "yes" {
			ip = body
		} else {
			fmt.Println("Could not get personal public IP")
			return
		}
	}

	urlRequest := fmt.Sprintf("http://ip-api.com/json/%s", ip)
	_, responseBody := httpGet(urlRequest)

	var IPInfo IPInfoStruct
	err := json.Unmarshal([]byte(responseBody), &IPInfo)
	if err != nil {
		fmt.Println("Error decoding JSON:", err)
		return
	}

	content := fmt.Sprintf("City: %s \nRegion: %s\nCountry: %s\nISP: %s\nCity Lat/Lon: %f / %f\n",
		IPInfo.City, IPInfo.Region, IPInfo.Country, IPInfo.ISP, IPInfo.Latitude, IPInfo.Longitude,
	)
	fmt.Println(content)

	fileName := getAvailableFileName("result")
	writeErr := saveToFile(fileName, content)
	if writeErr != nil {
		fmt.Println("error saving file:", err)
	}
}

func httpGet(url string) (string, string) {
	client := http.Client{
		Timeout: 5 * time.Second,
	} // avoid spamming requests

	response, err := client.Get(url)
	if err != nil {
		fmt.Println("Request error:", err)
		return "no", ""
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusOK {
		bodyBytes, err := io.ReadAll(response.Body)
		if err != nil {
			return "no", ""
		}
		return "yes", string(bodyBytes)
	}

	return "no", ""
}

func main() {
	fullName := flag.String("fn", "", "Search with full-name")
	ip := flag.String("ip", "", "Search with ip address")
	username := flag.String("u", "", "Search with username")
	flag.Parse()

	if *fullName != "" {
		requestFullname(*fullName)
	}

	if *ip != "" {
		requestIp(*ip)
	}

	if *username != "" {
		urls := map[string]string{
			"YouTube":    "https://www.youtube.com/@",
			"SoundCloud": "https://www.soundcloud.com/",
			"LinkedIn":   "https://www.linkedin.com/in/",
			"GitHub":     "https://github.com/",
			"Medium":     "https://medium.com/@",
		}

		content := ""

		for websiteName, url := range urls {
			fullURL := url + *username
			result, _ := httpGet(fullURL)
			content = content + fmt.Sprintf("%s: %s\n", websiteName, result)
		}

		fmt.Println(content)

		fileName := getAvailableFileName("result")
		writeErr := saveToFile(fileName, content)
		if writeErr != nil {
			fmt.Println("error saving file:", writeErr)
		}
	}

	if *fullName != "" && *ip != "" && *username != "" {
		fmt.Println("Invalid input, run with -fn, -ip or -u.")
	}
}

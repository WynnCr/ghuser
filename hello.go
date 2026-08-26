package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type User struct {
	Login       string `json:"login"`
	Name        string `json:"name"`
	PublicRepos int    `json:"public_repos"`
}

const url = "https://api.github.com/users/"

func main() {
	u := os.Args[1]
	userurl := url + u
	req, err := http.NewRequest(
		http.MethodGet,
		userurl,
		nil,
	)
	if err != nil {
		panic(err)
	}
	req.Header.Set("User-Agent", "geos")

	client := http.Client{}

	resp, _ := client.Do(req)
	if resp.StatusCode != http.StatusOK {
		fmt.Println("Request Failed: ", resp.Status)
		return
	}

	defer resp.Body.Close()

	var user User

	err = json.NewDecoder(resp.Body).Decode(&user)
	if err != nil {
		panic(err)
	}
	fmt.Println("Username : ", user.Login)
	fmt.Println("Name : ", user.Name)
	fmt.Println("Repos : ", user.PublicRepos)
	fmt.Println("Content-Type:", resp.Header.Get("Content-Type"))
}

package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"url_dwarfer/db"

	"github.com/nxtgo/env"
)

const SHORT_LEN = 6

func shortUrlProcess(errMsg *string, r *http.Request) string{
	if r.Method != http.MethodPost {
		return ""
	}

	err := r.ParseForm()
	if err != nil {
		return ""
	}

	code := r.PostFormValue("code")
	url := r.PostFormValue("url")

	if code != os.Getenv("DWARFER_USERCODE") {
		*errMsg = "Wrong code"
		return ""
	}

	if code == "" || url == "" {
		*errMsg = "Missing args"
		return ""
	}

	if !strings.Contains(url, ".") {
		*errMsg = "Invalid url"
		return ""
	}

	short := RandomString(SHORT_LEN)

	err = db.Insert(db.Dwarf{Original: url, Short: short})
	if err != nil {
		dwarf, _ := db.Get(url)
		short = dwarf.Short
	}

	return short
}

func homeViewHandler(w http.ResponseWriter, r *http.Request) {
	var errMsg string;

	shortenUrl := shortUrlProcess(&errMsg, r);

	if shortenUrl != "" {
		page, err := os.ReadFile("./code.html")
		if err != nil {
			log.Println("Code response page error ", err)
			http.Error(w, "Server internal error", 500)
			return
		}

		protocol := "http"
		if r.TLS != nil {
				protocol = "https"
		}

		fmt.Fprintf(w, string(page), fmt.Sprintf("%s://%s/g/%s",protocol, r.Host, shortenUrl))
		return
	}

	page, err := os.ReadFile("./page.html")
	if err != nil {
		log.Panic(err)
	}

	fmt.Fprintf(w, string(page), errMsg)
}

func dwarfHandler(w http.ResponseWriter, r *http.Request) {
	secs := strings.Split(r.RequestURI, "/")

	if len(secs) < 3 || secs[2] == ""{
    http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	short := secs[2]

	dwarf, err := db.Get(short)
	if err != nil {
    http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

  http.Redirect(w, r, dwarf.Original, http.StatusSeeOther)
}

func main() {
	err := env.Load(".env")
	if (err != nil){
		log.Panic("Env file missing")
	}

	port := os.Getenv("DWARFER_PORT")

	db.Ping()

	log.Println("Server listenning at " + port)

	http.HandleFunc("/", homeViewHandler)
	http.HandleFunc("/g/", dwarfHandler)
	err = http.ListenAndServe(":" + port, nil)

	if err != nil {
		log.Panic(err)
	}
}

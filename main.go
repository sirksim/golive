package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/fsnotify/fsnotify"
)

func handle(writer http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case "GET":
		path := request.URL
		if path.Path == "/" {
			fmt.Println("Serving ", "index.html")
			http.ServeFile(writer, request, "index.html")
			return
		}
		file_name := strings.TrimPrefix(path.Path, "/")
		fmt.Println("Serving ", file_name)
	case "POST":
		break
	}
}

func watchDir(path string) {
	fmt.Println("File watcher is active and listenning......")

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()

	err = watcher.Add(path)
	if err != nil {
		log.Fatal(err)
	}

	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			// reload the browser page
			log.Println("reloading browser: ", event)
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			log.Println("error:", err)
		}
	}

}

func main() {

	go watchDir(".")
	http.HandleFunc("/", handle)
	go func() {

		fmt.Println("Listenning on http://localhost:8080")
		err := http.ListenAndServe(":8080", nil)
		if err != nil {
			log.Fatal(err)
		}
	}()
	select {}
}

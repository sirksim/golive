package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/fsnotify/fsnotify"
)

var reloadChan = make(chan bool)
var injectedScript = "<script src='/__golive/sse.js'></script>"

const liveReloadScript = `if ("EventSource" in window) {
  const evtSource = new EventSource("/live-reload");

  evtSource.addEventListener("message", (e) => {
    if (e.data === "reload") {
      console.log("reloading page");
      evtSource.close();
      window.location.reload();
    }
  });

  evtSource.addEventListener("error", (e) => {
    console.error(e);
  });
}
`

func handle(writer http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case "GET":
		path := request.URL
		if path.Path == "/__golive/sse.js" {
			writer.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			writer.Header().Set("Cache-Control", "no-cache")
			writer.Write([]byte(liveReloadScript))
			return
		}
		fileName := strings.TrimPrefix(path.Path, "/")
		if path.Path == "/" {
			fileName = "index.html"
		}
		_, err := os.Stat(fileName)
		if os.IsNotExist(err) {
			fmt.Println("404 Not Found:", fileName)
			writer.Header().Set("Content-Type", "text/html; charset=utf-8")
			custom404 := fmt.Sprintf(`
				<!DOCTYPE html>
				<html lang="en">
				<head>
					<title>404 Not Found</title>
					<style>
						body { font-family: system-ui, sans-serif; text-align: center; padding-top: 20vh; }
					</style>
				</head>
				<body>
					<h2>404 - File Not Found</h2>
					<p>Looking for <code>%s</code>...</p>
					<p><em>(Live Server is watching. Create the file to auto-refresh!)</em></p>
					<p><a href="/">Go home</a></p>
					%s
				</body>
				</html>
			`, fileName, injectedScript)
			writer.WriteHeader(http.StatusNotFound)
			writer.Write([]byte(custom404))
			return
		}
		if strings.HasSuffix(fileName, ".html") {
			content, err := os.ReadFile(fileName)
			if err != nil {
				http.Error(writer, "Error reading file", http.StatusInternalServerError)
				return
			}
			htmlString := string(content)
			if strings.Contains(htmlString, "</body>") {
				htmlString = strings.Replace(htmlString, "</body>", injectedScript+"</body>", 1)
			} else {
				htmlString += injectedScript
			}
			writer.Header().Set("Content-Type", "text/html; charset=utf-8")
			writer.Write([]byte(htmlString))
			fmt.Println("Serving (with live-reload):", fileName)
			return
		}
		http.ServeFile(writer, request, fileName)
		fmt.Println("Serving ", fileName)
	case "POST":
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func watchDir(path string) {
	fmt.Println("File watcher is active and listening......")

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
			log.Println("reloading browser: ", event)
			select {
			case reloadChan <- true:
			default:
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			log.Println("error:", err)
		}
	}

}

func goliveHandle(writer http.ResponseWriter, request *http.Request) {

	writer.Header().Set("Content-Type", "text/event-stream")
	writer.Header().Set("Cache-Control", "no-cache")
	writer.Header().Set("Connection", "keep-alive")

	flusher, ok := writer.(http.Flusher)
	if !ok {
		http.Error(writer, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	for {
		select {
		case <-reloadChan:
			fmt.Fprintf(writer, "data: reload\n\n")
			flusher.Flush()

		case <-request.Context().Done():
			log.Println("Browser disconnected from live-reload")
			return
		}
	}
}

func main() {

	go watchDir(".")
	http.HandleFunc("/", handle)
	http.HandleFunc("/live-reload", goliveHandle)
	go func() {

		fmt.Println("Listening on http://localhost:8080")
		err := http.ListenAndServe(":8080", nil)
		if err != nil {
			log.Fatal(err)
		}
	}()
	select {}
}

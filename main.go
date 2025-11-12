package main

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
)

type Client struct {
}

var wg sync.WaitGroup

func main() {
	file, err := os.Open("urls.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	Scanner := bufio.NewScanner(file)
	fmt.Println("URL__________________________| Status | Error")
	for Scanner.Scan() {
		wg.Add(1)
		go checkURLS(Scanner.Text(), &wg)
	}
	wg.Wait()
	fmt.Println("Done")
}
func checkURLS(url string, wg *sync.WaitGroup) {
	resp, err := http.Get(url)
	defer wg.Done()
	if err != nil {
		fmt.Fprintf(os.Stdout, "%s |\t %d \t|\t %s\n", url, 0, err.Error())
		wg.Done()
		return
	}
	defer resp.Body.Close()
	fmt.Fprintf(os.Stdout, "%s |\t %d \t|\t %s\n", url, resp.StatusCode, "")
}

//План исправления (без кода):
//Исправь обработку ошибок — никогда не обращайся к resp, если err != nil
//Добавь sync.WaitGroup для ожидания завершения всех горутин
//Используй мьютекс или канал для синхронизации вывода в консоль
//Добавь recover() в горутины, чтобы паника одной не убивала всю программу
//Логируй ошибки сразу при их возникновении, не пытайся использовать потенциально nil объекты

package main

import (
	"fmt"
	"bufio"
	"os"
	"strconv"
	"strings"
)

// создание нового типа данных
type Route struct {
	Path string 
	Content string 
}

// написание функции для проверки контента
func matchRoute(routes []Route, path string) (string, bool) {
    pathParts := strings.Split(path, "/")

    for _, r := range routes {
        routeParts := strings.Split(r.Path, "/")
        if len(routeParts) != len(pathParts) {
            continue
        }

        var paramName, paramValue string
        matched := true

        for i := 0; i < len(pathParts); i++ {
            if strings.HasPrefix(routeParts[i], ":") {
                paramName = routeParts[i][1:]
                paramValue = pathParts[i]
            } else if routeParts[i] != pathParts[i] {
                matched = false
                break
            }
        }

        if !matched {
            continue
        }

        if paramValue != "" {
            placeholder := "{" + paramName + "}"
            if strings.Contains(r.Content, placeholder) {
                return strings.Replace(r.Content, placeholder, paramValue, 1), true
            }
            return r.Content + " " + paramValue, true
        }
        return r.Content, true
    }
    return "", false
}
func main() {
// читает строку из файла 
	scanner := bufio.NewScanner(os.Stdin)

//n для цикла, тут мы читаем значение n и после превращаем ее в тип данных int
	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())
	routes := make([]Route,0, n)

// повторение цикла n раз и 
	for i := 0; i < n ; i++ {
		scanner.Scan()

		//разделение на path и content
		line := scanner.Text()
		spaceIdx := strings.Index(line, " ")
		path := line[:spaceIdx]
		content := line[spaceIdx+1:]
		
		// тут мы используем наш тип данных Route и присваиваем ему переменные
		r := Route{Path: path, Content: content}
		// а тут мы добавляем наши Route значения в Routeризированный список
		routes = append(routes, r)
	}
	
	//Тут мы берем значения m, если в n нам надо было введенные данные распределить, то тут нам надо сверить есть ли такой content
	scanner.Scan()
	m, _ := strconv.Atoi(scanner.Text())

	// операция нахождения маршрута
	for k := 0; k < m; k++ {
		scanner.Scan()
		path := scanner.Text()

		// если есть такой content, то выводится этот же content, если же нет, то вывод ошибки
	result, ok := matchRoute(routes, path)
	if ok {
		fmt.Println(result)
	}else {
		fmt.Println("404 Not Found")
	}
	}
}
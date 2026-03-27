package main

import (
	"bytes"
	"fmt"
	"hw3/user"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	// "log"
)

// вам надо написать более быструю оптимальную этой функции
func FastSearch(out io.Writer) {
	/*
		!!! !!! !!!
		обратите внимание - в задании обязательно нужен отчет
		делать его лучше в самом начале, когда вы видите уже узкие места, но еще не оптимизировалм их
		так же обратите внимание на команду в параметром -http
		перечитайте еще раз задание
		!!! !!! !!!
	*/
	file, err := os.Open(filePath)
	if err != nil {
		panic(err)
	}

	defer file.Close()

	fileContents, err := io.ReadAll(file)
	if err != nil {
		panic(err)
	}

	r := regexp.MustCompile("@")
	seenBrowsers := make(map[string]bool)
	foundUsers := bytes.Buffer{}

	lines := strings.Split(string(fileContents), "\n")

	users := make([]*user.User, 0, len(lines))
	for _, line := range lines {
		var user user.User
		// fmt.Printf("%v %v\n", err, line)
		err := user.UnmarshalJSON([]byte(line))
		if err != nil {
			panic(err)
		}
		users = append(users, &user)
	}

	var android = regexp.MustCompile("Android")
	var msie = regexp.MustCompile("MSIE")

	for i, user := range users {

		isAndroid := false
		isMSIE := false

		for _, browser := range user.Browsers {
			// Check both patterns but only update map once per unique browser
			matchedAndroid := android.MatchString(browser)
			matchedMSIE := msie.MatchString(browser)
			
			if matchedAndroid {
				isAndroid = true
			}
			if matchedMSIE {
				isMSIE = true
			}
			
			// If browser matches either pattern, track uniqueness
			if matchedAndroid || matchedMSIE {
				if !seenBrowsers[browser] {
					seenBrowsers[browser] = true
				}
			}
		}

		if !(isAndroid && isMSIE) {
			continue
		}

		// log.Println("Android and MSIE user:", user["name"], user["email"])
		email := r.ReplaceAllString(user.Email, " [at] ")
		foundUsers.WriteByte('[')
		foundUsers.WriteString(strconv.Itoa(i))
		foundUsers.WriteString("] ")
		foundUsers.WriteString(user.Name)
		foundUsers.WriteString(" <")
		foundUsers.WriteString(email)
		foundUsers.WriteString(">\n")
	}
	uniqueBrowsers := len(seenBrowsers)

	fmt.Fprintln(out, "found users:\n"+foundUsers.String())
	fmt.Fprintln(out, "Total unique browsers", uniqueBrowsers)
}

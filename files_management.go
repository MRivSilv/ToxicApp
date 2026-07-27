package main

import (
	"encoding/csv"
	"fmt"
	"os"
)

func (s *Data) GetRows(pathfile string) *Data {
	file, err := os.Open(pathfile)
	if err != nil {
		fmt.Printf("Error opening file")
	}
	defer file.Close()
	reader := csv.NewReader(file)
	alldata, err := reader.ReadAll()
	if err != nil {
		fmt.Printf("Error reading data")
	}
	for i := 1; i < len(alldata); i++ {
		s.UserID = append(s.UserID, alldata[i][0])
		s.Username = append(s.Username, alldata[i][1])
	}
	return s
}

func GetUsernames(old, latest *Data) ([]string, []string) {
	var old_usernames []string
	var latest_usernames []string
	for i := 0; i < len(old.UserID); i++ {
		old_usernames = append(old_usernames, old.Username[i])
	}
	for i := 0; i < len(latest.UserID); i++ {
		latest_usernames = append(latest_usernames, latest.Username[i])
	}

	return old_usernames, latest_usernames

}

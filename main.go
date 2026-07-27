package main

import (
	"fmt"
)

func main() {
	//IM NEW TO GO SO IDK IF THIS STUFF IS RIGHT OR NOT,
	var d1 Data
	var d2 Data //I KNOW IT SEEMS KINDA WEIRD HAVING THESE TWO TOGETHER SO IMMA GO AND INVESTIGATE SOME STUFF
	var dif Diffs
	//HERE THE PROGRAM ACTUALLY STARTS
	pathfile_old := "PATH-TO-OLD-FILE" //DOWNLOAD IGFOLLOWER IN ANY CHROMIUM BROWSER SO YOU CAN GET THE ACTUAL CSV FILE THAT MAKES THIS WORK
	pathfile_latest := "PATH-TO-MOST-RECENT-FILE" //I GOT PLANS IN THE FUTURE FOR A CLI INTERFACE SO YOU CAN SELECT THE .CSV FILES
	latest := d1.GetRows(pathfile_latest)
	old := d2.GetRows(pathfile_old)

	oldbyte, latestbyte := GetUsernames(old, latest)
	dif.GetUnfollows(oldbyte, latestbyte)
	dif.GetFollows(latestbyte, oldbyte)

	for i := range dif.UserID {
		fmt.Println("==================")
		fmt.Println(dif.UserID[i])
		fmt.Println(dif.Action[i])
	}
}

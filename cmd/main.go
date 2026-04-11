package main

import (
	"fmt"
	"se-case/internal/githubapi"
)

func main() {

	client := githubapi.Create("")

	release, err := client.GetLastData("cli", "cli")
	if err != nil {
		fmt.Println(err)
	}

	fmt.Print(release.PublishedAt, release.TagName)

	//err = http.ListenAndServe(":8080", nil)
	//log.Fatal(err)

}

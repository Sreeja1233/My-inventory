package main

import "fmt"

func main() {
	app := App{}
	if err := app.Initialise(DBUser, DBPassword, DBName); err != nil {
		fmt.Println("Failed to initialize app:", err)
		return
	}

	fmt.Println("🚀 Server running at http://localhost:10000")
	app.Run("localhost:10000")
}

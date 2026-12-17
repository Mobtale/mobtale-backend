package main

import (
	"os"

	"github.com/Mobtale/mobtale-backend/internal/app"
)

func main() {
	os.Exit(app.RunWorker())
}

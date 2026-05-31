package main

import (
	"github.com/pauliusluksys/first-project/internal/db"
	ihttp "github.com/pauliusluksys/first-project/internal/http"
)

type config struct {
	projectName string       `default:"my-project"`
	workerCount int          `default:"5"`
	DB          db.Config    `required:"true"`
	HTTP        ihttp.Config `required:"true"`
}

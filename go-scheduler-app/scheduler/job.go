package scheduler

import (
	"fmt"
	"go-scheduler-app/model"
	"time"
)

func StartJob(internal time.Duration) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	status := model.Pending

	for t := range ticker.C {
		fmt.Println("Job Triggered at : ", t)

		status = model.Running
		fmt.Println("Status :", status)

		time.Sleep(2 * time.Second) 

		status = model.Completed
		fmt.Println("Status :", status)

		fmt.Println("Job Done .... !  ")
	}
}


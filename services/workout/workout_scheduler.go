package workout

import (
	"log"

	"github.com/robfig/cron/v3"
)

func StartWorkoutScheduler(service WorkoutService) {
	c := cron.New()

	_, err := c.AddFunc("* * * * *", func() {
		log.Printf("component=workout_scheduler event=scheduler_tick")

		if err := service.SendTodaysWorkoutEmail(); err != nil {
			log.Printf("component=workout_scheduler event=run_failed error=%q", err)
		}
	})

	if err != nil {
		log.Fatal(err)
	}

	c.Start()
}

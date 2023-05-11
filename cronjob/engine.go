package cronjob

type CronJob interface {
	run() error
}

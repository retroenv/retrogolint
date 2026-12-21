package invalid

func update(i int) {
	switch i {
	case 1:
		start()
		stop()
	case 2:
		exit()
	}
}

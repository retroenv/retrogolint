package invalid

func drain() {
loop:
	for {
		break loop
	}
	finish()
}

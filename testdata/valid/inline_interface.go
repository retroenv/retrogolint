package valid

type Writer interface {
	Write()
}

func Print(w Writer) {}

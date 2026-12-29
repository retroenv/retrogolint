package valid

type descriptor struct {
	Fd     int32
	Events int16
}

var descriptors = []descriptor{
	{Fd: 1, Events: 2},
	{Fd: 2, Events: 3},
}

package invalid

type descriptor struct {
	Fd     int32
	Events int16
}

var descriptors = []descriptor{{Fd: 1, Events: 2}}

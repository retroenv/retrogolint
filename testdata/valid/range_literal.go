package valid

const (
	pass00Name = "pass00"
	pass01Name = "pass01"
	pass02Name = "pass02"
	pass03Name = "pass03"
	pass04Name = "pass04"
	pass05Name = "pass05"
	pass06Name = "pass06"
	pass07Name = "pass07"
	pass08Name = "pass08"
	pass09Name = "pass09"
	pass10Name = "pass10"
	pass11Name = "pass11"
	pass12Name = "pass12"
	pass13Name = "pass13"
	pass14Name = "pass14"
	pass15Name = "pass15"
	pass16Name = "pass16"
	pass17Name = "pass17"
	pass18Name = "pass18"
	pass19Name = "pass19"
	pass20Name = "pass20"
	pass21Name = "pass21"
	pass22Name = "pass22"
	pass23Name = "pass23"
)

// passNames lists the passes that record activity.
var passNames = [...]string{
	pass00Name,
	pass01Name,
	pass02Name,
	pass03Name,
	pass04Name,
	pass05Name,
	pass06Name,
	pass07Name,
	pass08Name,
	pass09Name,
	pass10Name,
	pass11Name,
	pass12Name,
	pass13Name,
	pass14Name,
	pass15Name,
	pass16Name,
	pass17Name,
	pass18Name,
	pass19Name,
	pass20Name,
	pass21Name,
	pass22Name,
	pass23Name,
}

// recordPasses loops over the named list of pass names.
func recordPasses(record func(string)) {
	for _, name := range passNames {
		record(name)
	}

	for _, name := range []string{pass00Name, pass01Name} {
		record(name)
	}
}

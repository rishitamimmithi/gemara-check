package notes

import "list"

#Note: {
	title: =~"^[A-Z]"
	level: "low" | "high"
	size:  >=1
	tags: [string, ...string]
	_firstTag: list.Contains(["home", "work"], tags[0]) & true
}

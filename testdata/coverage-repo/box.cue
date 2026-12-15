package notes

#Box: {
	names: [...string]
	let _allowed = ["red", "blue"]
	for i, name in names {
		"_check\(i)": or(_allowed) & name
	}
}

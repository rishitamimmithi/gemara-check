// A tiny schema for the drift tests. The newer version wants sizes of 5 or more.
package drift

#Policy: {
	metadata: type: "Policy"
	size: int & >=5
}

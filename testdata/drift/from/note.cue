// A tiny schema for the drift tests. The older version allows sizes up to 10.
package drift

#Policy: {
	metadata: type: "Policy"
	size: int & <=10
}

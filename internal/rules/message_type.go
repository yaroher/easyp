package rules

import "strings"

func messageName(reference string) string {
	return reference[strings.LastIndex(reference, ".")+1:]
}

func messageFullName(pkg, reference string) string {
	if strings.HasPrefix(reference, ".") {
		return reference[1:]
	}

	if strings.Contains(reference, ".") || pkg == "" {
		return reference
	}

	return pkg + "." + reference
}

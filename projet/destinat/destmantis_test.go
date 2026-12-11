package destinat

import (
	"main/tools"
	"testing"
)

/*
Prerequis Mantis    accessible
*/

func TestDestMantis(t *testing.T) {

	de, err := NewDestMantis()
	tools.TEcheck(t, err, "NewDestMantis")
	defer de.Close()

	testDestination(t, de, "developer", "manager")
}

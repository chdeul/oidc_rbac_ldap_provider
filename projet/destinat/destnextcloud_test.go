package destinat

import (
	"main/tools"
	"testing"
)

/*
Prerequis NextCloud    accessible
*/

func TestDestNextCloud(t *testing.T) {

	de, err := NewDestNextCloud()
	tools.TEcheck(t, err, "NewDestNextCloud")
	defer de.Close()

	testDestination(t, de, "writer", "manager")
}

package destinat

import (
	"main/tools"
	"testing"
)

/*
Prerequis Portainer   accessible
*/

func TestPortainer(t *testing.T) {

	de, err := NewDestPortainer()
	tools.TEcheck(t, err, "NewDestPortainer")
	defer de.Close()

	testDestination(t, de, "Member", "Leader")
}

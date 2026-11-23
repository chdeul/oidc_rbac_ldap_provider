package destinat

import (
	"main/tools"
	"testing"
)

/*
Prerequis Mantis    accessible avec un Projet "Mon_Projet"
*/

func TestDestApi(t *testing.T) {

	de, err := NewDestApi("mantis")
	tools.TEcheck(t, err, "NewDestApi")
	defer de.Close()

	testDestination(t, de, "developer", "manager")
}

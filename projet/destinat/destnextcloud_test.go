package destinat

import (
	obj "main/objets"
	"main/tools"
	"testing"
)

/*
Prerequis NextCloud    accessible avec un Projet "Mon_Projet"
*/

func TestDestNextCloud(t *testing.T) {

	de, err := NewDestNextCloud()
	tools.TEcheck(t, err, "NewDestNextCloud")
	defer de.Close()

	tools.Recover()

	tools.Tcheck(t, de, "NewDestXxxxx")

	// users methods
	cuser := obj.User{Uid: "99", Identifiant: "xxxxx", NomComplet: "X Xxxx", AdresseMail: "xx@xxx.fr"}
	//err = de.CreateUser(&cuser)
	//tools.TEcheck(t, err, "create user")

	users := de.SearchUsers("xxxxx") // 3 letters min, no pattern
	tools.Tcheck(t, len(users) == 1, "search user")
	tools.Tcheck(t, users[0].AdresseMail == "xx@xxx.fr", "search user")

	cuser.AdresseMail = "zz@xyz.fr"
	cuser.NomComplet = "Z XYZ"
	err = de.UpdateUser(&cuser)
	tools.TEcheck(t, err, "update user")

	users = de.SearchUsers("xxxxx") // 3 letters min, no pattern
	tools.Tcheck(t, len(users) == 1, "search user")
	tools.Tcheck(t, users[0].AdresseMail == "zz@xyz.fr", "update user")
	tools.Tcheck(t, users[0].NomComplet == "Z XYZ", "update user")

	//testDestination(t, de, "developer", "manager")
}

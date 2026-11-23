package interf

import (
	obj "main/objets"
	"main/tools"
	"testing"
)

// Prerequis lancer une API REST ( ex: Mantis )

func TestRestInput(t *testing.T) {

	// Config appel api REST Mantis
	var cfg RestInputConfig
	err := tools.LoadAnyConfig("data/test/restInput.yml", &cfg)
	tools.TEcheck(t, err, "Load Rest Input Config")

	// Test 1 : recup Objet
	params := map[string]any{}
	params["token"] = "2YlTDV80nt8ZQhleYfi_CLfoyLZ1gR1T"
	ret := RestInputFct(&cfg, "GET", "test/1", params)
	tools.Tcheck(t, ret, "RestInputFct failed %v", ret)
	obj1 := obj.MapToUser(ret)
	tools.Tcheck(t, obj1, "RestInputFct type failed")
	tools.Tcheck(t, obj1.Identifiant == "administrator")
	tools.Tcheck(t, obj1.Uid == "1")
	tools.Tcheck(t, obj1.Roles == "administrator")

	// Test 2 : recup tableau d'objets
	params = map[string]any{}
	params["prj"] = "2"
	ret = RestInputFct(&cfg, "GET", "test2", params)
	tools.Tcheck(t, ret, "RestInputFct failed %v", ret)
	obj2, ok2 := ret.([]map[string]any)
	tools.Tcheck(t, ok2, "RestInputFct type failed")
	tools.Tcheck(t, len(obj2) > 0, "RestInputFct type failed")
	obj1 = obj.MapToUser(obj2[0])
	tools.Tcheck(t, obj1, "RestInputFct type failed")
	tools.Tcheck(t, obj1.Identifiant == "administrator")
	tools.Tcheck(t, obj1.Uid == "1")
	tools.Tcheck(t, obj1.Roles == "administrateur")

	// Test 3 : recup objet extrait en js
	params = map[string]any{}
	ret = RestInputFct(&cfg, "GET", "test3/test2?name=2", params)
	tools.Tcheck(t, ret, "RestInputFct failed %v", ret)
	obj1 = obj.MapToUser(ret)
	tools.Tcheck(t, obj1, "RestInputFct type failed")
	tools.Tcheck(t, obj1.Identifiant == "administrator")
	tools.Tcheck(t, obj1.Uid == "1")
	tools.Tcheck(t, obj1.Roles == "90:administrateur")
}

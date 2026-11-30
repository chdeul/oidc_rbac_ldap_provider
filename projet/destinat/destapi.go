package destinat

import (
	"fmt"
	"main/interf"
	obj "main/objets"
	"main/tools"
	"net/http"

	"resty.dev/v3"
)

/*
 * Rest API  : projects, users, rbac
 */

type DestApi struct {
	name string
	mbt  *resty.Client
	cfg  *interf.RestInputConfig
	api  string
}

func (de *DestApi) Name() string {
	return de.name
}

func NewDestApi(tool string) (*DestApi, error) {

	var err error = fmt.Errorf("config")
	cfg := tools.Cfg.DestApi[tool]
	if tools.Check(cfg) {

		var cfgApi interf.RestInputConfig
		err = tools.LoadAnyConfig(cfg, &cfgApi)
		if tools.CheckError(err) {

			// cree le client d'API Rest Mantisbt
			client := resty.New().SetDebug(false)
			// client.SetAuthToken(cfg.HeadAuth)
			client.SetHeader("Authorization", cfgApi.HeadAuth)

			// Trust cert if any
			tools.RestyLoadTrustedCertFiles(client, cfgApi.CertFile, cfgApi.Insecure)

			// Memorize configuration
			dest := DestApi{name: tool, cfg: &cfgApi, mbt: client}
			dest.api = dest.cfg.BaseUrl
			return &dest, nil
		}
	}
	return nil, nil
}

func (de *DestApi) Close() {
	if de.cfg != nil {
		de.mbt.Close()
		de.cfg = nil
	}
}

// projects methodes

func (de *DestApi) SearchUsersRole(prj *obj.Project) []*obj.User {
	// Appel rest
	var params map[string]any
	params = make(map[string]any, 1)
	params["pid"] = prj.Pid
	ret := interf.RestInputFct(de.cfg, http.MethodGet, "project/users?name="+prj.Identifiant, params)
	if tools.Check(ret, "Rest Api SearchUsersRole call") {
		// Conversion array of map[string]string to array of Project
		table := obj.MapToUsers(ret)
		return table
	}
	return nil
}

func (de *DestApi) SearchProjects(projet string) []*obj.Project {

	// Appel rest
	ret := interf.RestInputFct(de.cfg, http.MethodGet, "projects?name="+projet, nil)
	if tools.Check(ret, "Rest Api SearchProjects call") {
		// Conversion array of map[string]string to array of Project
		table := obj.MapToProjects(ret)
		return table
	}
	return nil
}

func (de *DestApi) CreateProject(prj *obj.Project) error {
	return nil
}

func (de *DestApi) UpdateProject(prj *obj.Project) error {
	return nil
}

func (de *DestApi) DeleteProject(prj *obj.Project) error {
	return nil
}

//  users methodes

func (de *DestApi) SearchUsers(ident string) []*obj.User {

	// Appel rest
	ret := interf.RestInputFct(de.cfg, http.MethodGet, "users?ident="+ident, nil)
	if tools.Check(ret, "Rest Api SearchUsers call") {
		// Conversion array of map[string]string to array of Project
		table := obj.MapToUsers(ret)
		return table
	}
	return nil
}

func (de *DestApi) CreateUser(user *obj.User) error {

	// Appel rest
	var params map[string]any
	params = make(map[string]any, 6)
	params["uid"] = user.Uid
	params["ident"] = user.Identifiant
	params["passwd"] = user.MotDePasse
	params["fname"] = user.NomComplet
	params["mail"] = user.AdresseMail
	params["role"] = user.Roles
	ret := interf.RestInputFct(de.cfg, http.MethodPost, "user", params)
	if tools.Check(ret, "Rest Api CreateUser call") {
		u := obj.MapToUser(ret)
		if tools.Check(u, "Rest Api CreateUser return") {
			user.Uid = u.Uid
			return nil
		}
	}
	return fmt.Errorf("Rest Api CreateUser call")
}

func (de *DestApi) UpdateUser(user *obj.User) error {

	// Appel rest
	var params map[string]any
	params = make(map[string]any, 6)
	params["uid"] = user.Uid
	params["ident"] = user.Identifiant
	params["passwd"] = user.MotDePasse
	params["fname"] = user.NomComplet
	params["mail"] = user.AdresseMail
	params["role"] = user.Roles
	ret := interf.RestInputFct(de.cfg, http.MethodPut, "user", params)
	if tools.Check(ret, "Rest Api UpdateUser call") {
		return nil
	}
	return fmt.Errorf("Rest Api UpdateUser call")
}

func (de *DestApi) DeleteUser(user *obj.User) error {

	// Appel rest
	var params map[string]any
	params = make(map[string]any, 6)
	params["uid"] = user.Uid
	params["ident"] = user.Identifiant
	params["passwd"] = user.MotDePasse
	params["fname"] = user.NomComplet
	params["mail"] = user.AdresseMail
	params["role"] = user.Roles
	ret := interf.RestInputFct(de.cfg, http.MethodDelete, "user", params)
	if tools.Check(ret, "Rest Api DeleteUser call") {
		return nil
	}
	return fmt.Errorf("Rest Api DeleteUser call")
}

// role methodes

func (de *DestApi) GetRole(prj *obj.Project, user *obj.User) string {

	// Appel rest
	var params map[string]any
	params = make(map[string]any, 2)
	params["pid"] = prj.Pid
	params["uid"] = user.Uid
	ret := interf.RestInputFct(de.cfg, http.MethodGet, "role?name="+prj.Identifiant+"&ident="+user.Identifiant, params)
	if tools.Check(ret, "Rest Api GetRole call") {
		u := obj.MapToUser(ret)
		if tools.Check(u, "Rest Api GetRole return") {
			return u.Roles
		}
	}
	return ""
}

func (de *DestApi) CreateRole(prj *obj.Project, user *obj.User, role string) error {

	// Appel rest
	var params map[string]any
	params = make(map[string]any, 5)
	params["pid"] = prj.Pid
	params["name"] = prj.Identifiant
	params["uid"] = user.Uid
	params["ident"] = user.Identifiant
	params["role"] = role
	ret := interf.RestInputFct(de.cfg, http.MethodPost, "role", params)
	if tools.Check(ret, "Rest Api CreateRole call") {
		return nil
	}
	return fmt.Errorf("Rest Api CreateRole call")
}

func (de *DestApi) UpdateRole(prj *obj.Project, user *obj.User, role string) error {

	// Appel rest
	var params map[string]any
	params = make(map[string]any, 5)
	params["pid"] = prj.Pid
	params["name"] = prj.Identifiant
	params["uid"] = user.Uid
	params["ident"] = user.Identifiant
	params["role"] = role
	ret := interf.RestInputFct(de.cfg, http.MethodPut, "role", params)
	if tools.Check(ret, "Rest Api UpdateRole call") {
		return nil
	}
	return fmt.Errorf("Rest Api UpdateRole call")

}

func (de *DestApi) DeleteRole(prj *obj.Project, user *obj.User) error {

	// Appel rest
	var params map[string]any
	params = make(map[string]any, 4)
	params["pid"] = prj.Pid
	params["name"] = prj.Identifiant
	params["uid"] = user.Uid
	params["ident"] = user.Identifiant
	ret := interf.RestInputFct(de.cfg, http.MethodDelete, "role", params)
	if tools.Check(ret, "Rest Api DeleteRole call") {
		return nil
	}
	return fmt.Errorf("Rest Api DeleteRole call")
}

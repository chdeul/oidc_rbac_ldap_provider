package destinat

import (
	"errors"
	"fmt"
	obj "main/objets"
	"main/tools"
	"maps"
	"slices"
	"strconv"

	"resty.dev/v3"
)

// Authorization: Bearer <token_oauth_admin>
// https://portainer.example.com/api/v1/orgs

type DestPortainer struct {
	cfg  *tools.DestCfg
	port *resty.Client
	api  string
}

func (de *DestPortainer) Name() string {
	return "portainer"
}

func NewDestPortainer() (*DestPortainer, error) {

	// Charge la configuration
	cfg := tools.Cfg.Dest["portainer"]
	if tools.Check(cfg) {
		// cree le client d'API Rest portainer
		client := resty.New().SetDebug(false)

		// Trust portainer cert if any
		client.SetTLSClientConfig(tools.LoadTrustedCertFiles())

		// Memorize configuration
		dest := DestPortainer{cfg: &cfg, port: client}
		dest.api = dest.cfg.BaseUrl

		// Authentication
		var result struct {
			Jwt string `json:"jwt"`
		}
		resp, err := dest.port.R().
			SetBody(map[string]string{"Username": cfg.IdentAccess, "Password": cfg.TokenPasswd}).
			SetResult(&result).
			Post(dest.api + "/auth")
		if err != nil || resp.StatusCode() != 200 {
			tools.Error("Recherche projet portainer %v", err)
			return nil, err
		}
		client.SetAuthScheme("Bearer")
		client.SetAuthToken(result.Jwt)
		return &dest, nil
	}
	return nil, nil
}

func (de *DestPortainer) Close() {
	if de.cfg != nil {
		// Logout
		resp, err := de.port.R().Post(de.api + "/auth/logout")
		if err != nil || resp.StatusCode() != 204 {
			tools.Error("Logout portainer %v", err)
		}
		de.port.Close()
		de.cfg = nil
	}
}

func (de *DestPortainer) SearchProject(projet string) *obj.Project {

	// Table de la réponse portainer
	var result []struct {
		Id          int    `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	resp, err := de.port.R().
		SetResult(&result).
		Get(de.api + "/endpoint_groups")

	if err != nil {
		tools.Error("Recherche projet portainer %v", err)
		return nil
	}
	if resp.StatusCode() != 200 { // ok
		tools.Debug("Recherche projet portainer %s", resp.String())
		return nil
	}
	// Chercher
	var prj *obj.Project
	for _, g := range result {
		if g.Name == projet {
			prj = obj.NewProject(strconv.Itoa(g.Id), projet, g.Name, g.Description, "")
			return prj
		}
	}
	tools.Debug("Recherche projet portainer %s", resp.String())
	return prj
}

func (de *DestPortainer) CreateProject(prj *obj.Project) error {

	// group  avec 2 teams associés : prj_leaders, prj_members
	//          3eme team  admins : communes à tous projets
	var result struct {
		Id int `json:"id"`
	}
	resp, err := de.port.R().
		SetBody(map[string]any{
			"name":        prj.Identifiant,
			"description": prj.Description,
		}).
		SetResult(&result).
		Post(de.api + "/endpoint_groups")

	if err != nil {
		tools.Error("Create project portainer %v", err)
		return err
	}
	if resp.StatusCode() != 200 {
		tools.Error("Create project portainer %s", resp.String())
		return fmt.Errorf("Create failed")
	}
	prj.Pid = strconv.Itoa(result.Id)
	return de.createTeams(prj)
}

func (de *DestPortainer) UpdateProject(prj *obj.Project) error {

	resp, err := de.port.R().
		SetPathParam("pid", prj.Pid).
		SetBody(map[string]any{
			"name":        prj.Identifiant,
			"description": prj.Description,
		}).
		Put(de.api + "/endpoint_groups/{pid}")

	if err != nil {
		tools.Error("Update project portainer %v", err)
		return err
	}
	if resp.StatusCode() != 200 { // Search ok
		tools.Error("Update project portainer %s", resp.String())
		return fmt.Errorf("Update failed")
	}
	return nil
}

func (de *DestPortainer) DeleteProject(prj *obj.Project) error {

	// Detruit le group
	resp, err := de.port.R().
		SetPathParam("pid", prj.Pid).
		Delete(de.api + "/endpoint_groups/{pid}")
	if err != nil {
		tools.Error("Delete project portainer %v", err)
		return err
	}
	if resp.StatusCode() != 204 {
		return tools.Error("Delete project portainer %s", resp.String())
	}
	return de.deleteTeams(prj)
}

// Methodes d'interface

func (de *DestPortainer) SearchUsersRole(prj *obj.Project) []*obj.User {

	// Chercher les roles sur le projet
	var result struct {
		Teams map[string]struct {
			//Namespaces []string `json:"Namespaces"`
		} `json:"TeamAccessPolicies"`
		Users map[string]struct {
			//Namespaces []string `json:"Namespaces"`
		} `json:"UserAccessPolicies"`
	}
	resp, err := de.port.R().
		SetPathParam("gid", prj.Pid).
		SetResult(&result).
		Get(de.api + "/endpoint_groups/{gid}")

	if err != nil {
		tools.Error("Get users roles portainer %v", err)
		return nil
	}
	if resp.StatusCode() != 200 { // ok
		tools.Debug("Get users roles portainer %s", resp.String())
		return nil
	}

	// Chercher les utilisateurs
	var users []struct {
		Id       int    `json:"Id"`
		Role     int    `json:"Role"`
		Username string `json:"Username"`
	}
	resp, err = de.port.R().
		SetResult(&users).
		Get(de.api + "/users")

	if err != nil {
		tools.Error("Recherche utilisateur portainer %v", err)
		return nil
	}
	if resp.StatusCode() != 200 { // Search ok
		tools.Debug("Recherche utilisateur portainer %s", resp.String())
		return nil
	}
	// Init Liste en Retour
	mapu := map[string]*obj.User{}

	// Chercher les membres et roles de chaque team
	for tid := range result.Teams {

		// Get membres
		var members []struct {
			Id   int `json:"Id"`
			UId  int `json:"UserID"`
			TId  int `json:"TeamID"`
			Role int `json:"Role"`
		}
		resp, err = de.port.R().
			SetPathParam("tid", tid).
			SetResult(&members).
			Get(de.api + "/teams/{tid}/memberships")

		if err != nil {
			tools.Error("Get users roles portainer %v", err)
			return nil
		}
		if resp.StatusCode() != 200 { // Created
			tools.Error("Get users roles portainer %s", resp.String())
			return nil
		}
		for _, m := range members {
			for _, u := range users {
				if u.Id == m.UId {
					user := mapu[u.Username]
					role := "Member"
					if m.Role == 1 {
						role = "Leader"
					}
					if user == nil {
						user = obj.NewUser(strconv.Itoa(u.Id), u.Username, "", u.Username, "", role)
						mapu[user.Uid] = user
					}
					if m.Role == 1 && user.Roles != "Leader" {
						user.Roles = "Leader"
					}
				}
			}
		}
	}
	// Chercher les users et roles  individuels
	for uid := range result.Users {
		id, err := strconv.Atoi(uid)
		if err != nil {
			tools.Error("Get users roles portainer %v", err)
			return nil
		}
		for _, u := range users {
			if u.Id == id {
				user := mapu[u.Username]
				if user == nil {
					user := obj.NewUser(uid, u.Username, "", u.Username, "", "Member")
					mapu[user.Uid] = user
				}
			}
		}
	}
	// Map to slice
	return slices.Collect(maps.Values(mapu))
}

func (de *DestPortainer) GetRole(prj *obj.Project, user *obj.User) string {
	ids := de.searchUserProject(prj, user)
	if len(ids) == 4 {
		role := "Member"
		if ids[3] == 1 {
			role = "Leader"
		}
		return role
	}
	return ""
}

func (de *DestPortainer) CreateRole(prj *obj.Project, user *obj.User, role string) error {

	team := de.searchTeams(prj.Identifiant)
	if team == "" {
		return tools.Error("Creer role portainer")
	}
	tid, err := strconv.Atoi(team)
	if err != nil {
		return tools.Error("Creer role portainer")
	}
	rid := 2
	if role == "Leader" {
		rid = 1
	}
	uid, err := strconv.Atoi(user.Uid)
	if err != nil {
		tools.Error("Creer role portainer")
		return nil
	}
	// Creer un membre
	resp, err := de.port.R().
		SetBody(map[string]any{
			"UserId": uid,
			"TeamId": tid,
			"Role":   rid,
		}).
		Post(de.api + "/team_memberships")

	if err != nil {
		tools.Error("Creer utilisateur portainer %v", err)
		return err
	}
	if resp.StatusCode() == 200 { // Created
		return nil
	}
	return tools.Error("Creer role portainer %s", resp.String())
}

func (de *DestPortainer) UpdateRole(prj *obj.Project, user *obj.User, role string) error {

	// Role actuel
	ids := de.searchUserProject(prj, user)
	if ids == nil {
		return tools.Error("Update role portainer")
	}

	// Nouveau role
	rid := 2
	if role == "Leader" {
		rid = 1
	}

	// Update un membre
	resp, err := de.port.R().
		SetPathParam("mid", strconv.Itoa(ids[0])).
		SetBody(map[string]int{
			"UserId": ids[1],
			"TeamId": ids[2],
			"Role":   rid,
		}).
		Put(de.api + "/team_memberships/{mid}")

	if err != nil {
		tools.Error("Update role portainer %v", err)
		return err
	}
	if resp.StatusCode() == 200 {
		return nil
	}
	return tools.Error("Update role portainer %s", resp.String())
}

func (de *DestPortainer) DeleteRole(prj *obj.Project, user *obj.User) error {

	// Role actuel
	ids := de.searchUserProject(prj, user)
	if ids == nil {
		return tools.Error("Delete role portainer")
	}
	// Enlever un membre
	resp, err := de.port.R().
		SetPathParam("mid", strconv.Itoa(ids[0])).
		Delete(de.api + "/team_memberships/{mid}")

	if err != nil {
		tools.Error("Delete role portainer %v", err)
		return err
	}
	if resp.StatusCode() == 204 {
		return nil
	}
	return tools.Error("Delete role portainer %s", resp.String())
}

// portainer users methodes

func (de *DestPortainer) SearchUser(ident string) *obj.User {

	// Table de la réponse portainer
	var result []struct {
		Id       int    `json:"Id"`
		Role     int    `json:"Role"`
		Username string `json:"Username"`
	}
	// Chercher les utilisateurs  GET /users
	resp, err := de.port.R().
		SetResult(&result).
		Get(de.api + "/users")

	if err != nil {
		tools.Error("Recherche utilisateur portainer %v", err)
		return nil
	}
	if resp.StatusCode() == 200 { // Search ok
		for _, u := range result {
			if u.Username == ident {
				role := ""
				if u.Role == 1 {
					role = "Administrator"
				}
				user := obj.NewUser(strconv.Itoa(u.Id), ident, "", u.Username, "", role)
				return user
			}
		}
		tools.Debug("Recherche utilisateur portainer %s", resp.String())
		return nil
	}
	tools.Error("Recherche utilisateur portainer %s", resp.String())
	return nil
}

func (de *DestPortainer) CreateUser(user *obj.User) error {

	// Réponse portainer
	var result struct {
		Id int `json:"Id"`
	}
	// Creer un utilisateur  POST /users
	resp, err := de.port.R().
		SetBody(map[string]any{
			"Username": user.Identifiant,
			"Password": "@dm1nP0rt@1n3r",
			"Role":     2,
		}).
		SetResult(&result).
		Post(de.api + "/users")

	if err != nil {
		tools.Error("Creer utilisateur portainer %v", err)
		return err
	}
	if resp.StatusCode() == 200 { // Created
		user.Uid = strconv.Itoa(result.Id)
		return nil
	}
	tools.Error("Creer utilisateur portainer %s", resp.String())
	return errors.New(resp.String())
}

func (de *DestPortainer) UpdateUser(user *obj.User) error {
	// Rien à Mettre à jour
	return nil
}

func (de *DestPortainer) DeleteUser(user *obj.User) error {

	// Mettre à jour un utilisateur
	resp, err := de.port.R().
		SetPathParams(map[string]string{
			"uid": user.Uid,
		}).
		Delete(de.api + "/users/{uid}")

	if err != nil {
		tools.Error("Suppression utilisateur portainer %v", err)
		return err
	}
	if resp.StatusCode() == 204 { // ok
		return nil
	}
	return tools.Error("Suppression utilisateur portainer %s", resp.String())
}

func (de *DestPortainer) searchTeams(projet string) string {

	// List of existing teams
	var result []struct {
		Id   int    `json:"id"`
		Name string `json:"name"`
	}
	resp, err := de.port.R().
		SetResult(&result).
		Get(de.api + "/teams")

	if err != nil {
		tools.Error("Recherche teams portainer %v", err)
		return ""
	}
	if resp.StatusCode() != 200 {
		tools.Error("Recherche teams portainer %s", resp.String())
		return ""
	}
	for _, t := range result {
		if t.Name == projet {
			return strconv.Itoa(t.Id)
		}
	}
	return ""
}

func (de *DestPortainer) createTeams(prj *obj.Project) error {
	var result struct {
		Id int `json:"id"`
	}
	// team
	resp, err := de.port.R().
		SetBody(map[string]any{
			"Name": prj.Identifiant,
		}).
		SetResult(&result).
		Post(de.api + "/teams")

	if err != nil {
		tools.Error("Create team project portainer %v", err)
		return err
	}
	if resp.StatusCode() != 200 {
		tools.Error("Create team project portainer %s", resp.String())
		return fmt.Errorf("Create failed")
	}
	// Associe au groupe
	resp, err = de.port.R().
		SetPathParam("gid", prj.Pid).
		SetBody(map[string]any{
			"TeamAccessPolicies": map[string]any{
				strconv.Itoa(result.Id): map[string]int{"RoleId": 3},
			},
		}).
		Put(de.api + "/endpoint_groups/{gid}")

	if err != nil {
		tools.Error("Create team project portainer %v", err)
		return err
	}
	if resp.StatusCode() != 200 {
		tools.Error("Create team project portainer %s", resp.String())
		return fmt.Errorf("Create failed")
	}
	return nil
}

func (de *DestPortainer) deleteTeams(prj *obj.Project) error {

	tid := de.searchTeams(prj.Identifiant)
	if tid != "" {
		resp, err := de.port.R().
			SetPathParam("tid", tid).
			Delete(de.api + "/teams/{tid}")

		if err != nil {
			return tools.Error("Delete team project portainer %v", err)
		}
		if resp.StatusCode() != 204 {
			return tools.Error("Delete team project portainer %s", resp.String())
		}
	}
	return nil
}

func (de *DestPortainer) searchUserProject(prj *obj.Project, user *obj.User) []int {

	stid := de.searchTeams(prj.Identifiant)
	if stid == "" {
		tools.Error("Get role portainer")
		return nil
	}
	// Get membres
	var result []struct {
		Id   int `json:"Id"`
		UId  int `json:"UserID"`
		TId  int `json:"TeamID"`
		Role int `json:"Role"`
	}
	resp, err := de.port.R().
		SetPathParam("tid", stid).
		SetResult(&result).
		Get(de.api + "/teams/{tid}/memberships")

	if err != nil {
		tools.Error("Get role portainer %v", err)
		return nil
	}
	if resp.StatusCode() != 200 { // Created
		tools.Error("Get role portainer %s", resp.String())
	}
	uid, err := strconv.Atoi(user.Uid)
	if err != nil {
		tools.Error("Update role portainer")
		return nil
	}
	for _, m := range result {
		if m.UId == uid {
			return []int{m.Id, m.UId, m.TId, m.Role}
		}
	}
	return nil
}

package destinat

import (
	"errors"
	"fmt"
	obj "main/objets"
	"main/tools"
	"strconv"
	"strings"

	"resty.dev/v3"
)

// Authorization: Bearer <token_oauth_admin>
// https://gitlab.example.com/api/v4/projects

type DestGitlab struct {
	cfg  *tools.DestCfg
	glab *resty.Client
	api  string
}

func (de *DestGitlab) Name() string {
	return "gitlab"
}

func NewDestGitlab() (*DestGitlab, error) {

	// Charge la configuration
	cfg := tools.Cfg.Dest["gitlab"]
	if tools.Check(cfg) {
		// cree le client d'API Rest gitlab
		client := resty.New().SetDebug(false)
		client.SetAuthToken(cfg.TokenPasswd)

		// Trust gitlab cert if any
		client.SetTLSClientConfig(tools.LoadTrustedCertFiles())

		// Memorize configuration
		dest := DestGitlab{cfg: &cfg, glab: client}
		dest.api = dest.cfg.BaseUrl + dest.cfg.IdentAccess
		return &dest, nil
	}
	return nil, nil
}

func (de *DestGitlab) Close() {
	if de.cfg != nil {
		de.glab.Close()
		de.cfg = nil
	}
}

// Roles / Levels Gitlab-ce

func gitlabRole(level int) string {
	switch level {
	case 0:
		return "No access"
	case 5:
		return "Minimal access"
	case 10:
		return "Guest"
	case 15:
		return "Planner"
	case 20:
		return "Reporter"
	case 25:
		return "Security Manager"
	case 30:
		return "Developer"
	case 40:
		return "Maintainer"
	case 50:
		return "Owner"
	default:
		return strconv.Itoa(level)
	}
}

func gitlabLevel(role string) int {
	switch role {
	case "No access":
		return 0
	case "Minimal access":
		return 5
	case "Guest":
		return 10
	case "Planner":
		return 15
	case "Reporter":
		return 20
	case "Security Manager":
		return 25
	case "Developer":
		return 30
	case "Maintainer":
		return 40
	case "Owner":
		return 50
	default:
		return 30
	}
}

func (de *DestGitlab) SearchProject(projet string) *obj.Project {

	// Chercher le projet ou group  à partir de son nom

	// Projet => group or project
	categ := "groups"
	if strings.HasSuffix(projet, ".git") {
		categ = "projects"
	}
	// Table de la réponse gitlab
	var result []struct {
		Id          int    `json:"id"`
		Name        string `json:"name"`
		Path        string `json:"path_with_namespace"`
		GPath       string `json:"full_path"`
		Description string `json:"description"`
		Visibilite  string `json:"visibility"`
	}

	// Chercher
	resp, err := de.glab.R().
		SetQueryParams(map[string]string{"search": projet}).
		SetResult(&result).
		Get(de.api + "/" + categ)

	if err != nil {
		tools.Error("Recherche projet gitlab %v", err)
		return nil
	}
	// Conversion en Table rendue
	var prj *obj.Project
	if resp.StatusCode() == 200 { // Search ok
		// Conversion en Table rendue  ( .git for projects )
		for _, p := range result {
			if p.GPath == projet {
				prj = obj.NewProject(strconv.Itoa(p.Id), projet, p.Name, p.Description, p.Visibilite)
			}
		}
	} else {
		tools.Error("Recherche  gitlab %s", resp.String())
	}
	return prj
}

func (de *DestGitlab) CreateProject(prj *obj.Project) error {

	var result struct {
		Id int `json:"id"`
	}
	var tabr []struct {
		Id int `json:"id"`
	}
	// Projet => group or project
	categ := "groups"
	iparent := "parent_id"
	if strings.HasSuffix(prj.Identifiant, ".git") {
		categ = "projects"
		iparent = "namespace_id"

	}
	// Parent group
	path := ""
	parent := 0
	parentPath := ""
	idx := strings.LastIndex(prj.Identifiant, "/")
	if idx < 0 {
		parentPath = ""
		path = prj.Identifiant
	} else {
		parentPath = prj.Identifiant[0:idx]
		path = prj.Identifiant[idx:]
	}

	if parentPath != "" {
		// Chercher le group parent d'abord
		resp, err := de.glab.R().
			SetQueryParams(map[string]string{
				"search": parentPath,
			}).
			SetResult(&tabr).
			Get(de.api + "/groups")

		if err != nil {
			tools.Error("Recherche groups gitlab %v", err)
			return err
		}
		if resp.StatusCode() == 200 && len(tabr) == 1 { // Search ok
			parent = tabr[0].Id
		} else {
			tools.Error("Recherche groups gitlab %s", resp.String())
			return fmt.Errorf("Not found")
		}
		resp, err = de.glab.R().
			SetBody(map[string]any{
				"path":        path,
				"name":        prj.NomComplet,
				"description": prj.Description,
				iparent:       parent,
				"visibility":  prj.Visibilite,
			}).
			SetResult(&result).
			Post(de.api + "/" + categ)

		if err != nil {
			tools.Error("Create project gitlab %v", err)
			return err
		}
		if resp.StatusCode() > 210 { // ok
			tools.Error("Create project gitlab %s", resp.String())
			return fmt.Errorf("Create failed")
		}

	} else {

		resp, err := de.glab.R().
			SetBody(map[string]any{
				"path":        path,
				"name":        prj.NomComplet,
				"description": prj.Description,
				"visibility":  prj.Visibilite,
			}).
			SetResult(&result).
			Post(de.api + "/" + categ)

		if err != nil {
			tools.Error("Create project gitlab %v", err)
			return err
		}
		if resp.StatusCode() > 210 { // ok
			tools.Error("Create project gitlab %s", resp.String())
			return fmt.Errorf("Create failed")
		}
	}

	prj.Pid = strconv.Itoa(result.Id)
	return nil
}

func (de *DestGitlab) UpdateProject(prj *obj.Project) error {

	categ := "groups"
	if strings.HasSuffix(prj.Identifiant, ".git") {
		categ = "projects"
	}
	resp, err := de.glab.R().
		SetBody(map[string]any{
			"name":        prj.NomComplet,
			"description": prj.Description,
			"visibility":  prj.Visibilite,
		}).
		Put(de.api + "/" + categ + "/" + prj.Pid)

	if err != nil {
		tools.Error("Update project gitlab %v", err)
		return err
	}
	if resp.StatusCode() != 200 { // Search ok
		tools.Error("Update project gitlab %s", resp.String())
		return fmt.Errorf("Update failed")
	}
	return nil
}

func (de *DestGitlab) DeleteProject(prj *obj.Project) error {
	categ := "groups"
	if strings.HasSuffix(prj.Identifiant, ".git") {
		categ = "projects"
	}
	resp, err := de.glab.R().
		SetPathParam("id", prj.Pid).
		SetPathParam("path", prj.Identifiant).
		Delete(de.api + "/" + categ + "/{id}")

	if err != nil {
		tools.Error("Delete project gitlab %v", err)
		return err
	}
	if resp.StatusCode() > 210 { // ok
		tools.Error("Delete project gitlab %s", resp.String())
		return fmt.Errorf("Delete failed")
	}
	return nil
}

// Methodes d'interface

func (de *DestGitlab) SearchUsersRole(prj *obj.Project) []*obj.User {

	// Table de la réponse gitlab
	var result []struct {
		Id       int    `json:"id"`
		Username string `json:"username"`
		Name     string `json:"name"`
		Email    string `json:"email"`
		Level    int    `json:"access_level"`
	}
	categ := "groups"
	if strings.HasSuffix(prj.Identifiant, ".git") {
		categ = "projects"
	}
	// Chercher les roles  GET /members
	resp, err := de.glab.R().
		SetPathParams(map[string]string{
			"pid": prj.Pid,
		}).
		SetResult(&result).
		Get(de.api + "/" + categ + "/{pid}/members/all")

	if err != nil {
		tools.Error("Recherche users roles gitlab %v", err)
		return nil
	}
	if resp.StatusCode() == 200 { // Search ok

		// Creer le tableau avec leur role et id gitlab
		tab := make([]*obj.User, len(result))
		for i, r := range result {
			u := new(obj.User)
			u.Uid = strconv.Itoa(r.Id)
			u.Identifiant = r.Username
			u.NomComplet = r.Name
			u.AdresseMail = r.Email
			u.Roles = gitlabRole(r.Level)
			tab[i] = u
		}
		return tab
	}
	return nil
}

func (de *DestGitlab) GetRole(prj *obj.Project, user *obj.User) string {

	// Table de la réponse gitlab
	var result struct {
		Id    int `json:"id"`
		Level int `json:"access_level"`
	}
	categ := "groups"
	if strings.HasSuffix(prj.Identifiant, ".git") {
		categ = "projects"
	}
	// Chercher les roles  GET /members
	resp, err := de.glab.R().
		SetPathParams(map[string]string{
			"pid": prj.Pid,
			"uid": user.Uid,
		}).
		SetResult(&result).
		Get(de.api + "/" + categ + "/{pid}/members/all/{uid}")

	if err != nil {
		tools.Error("Recherche roles gitlab %v", err)
		return ""
	}
	if resp.StatusCode() == 200 { // Search ok
		return gitlabRole(result.Level)
	}
	// tools.Debug("Aucun role gitlab %s", resp.String())
	return ""
}

func (de *DestGitlab) CreateRole(prj *obj.Project, user *obj.User, role string) error {

	categ := "groups"
	if strings.HasSuffix(prj.Identifiant, ".git") {
		categ = "projects"
	}

	// Creer un utilisateur  POST /users
	resp, err := de.glab.R().
		SetPathParams(map[string]string{
			"pid": prj.Pid,
		}).
		SetBody(map[string]string{
			"user_id":      user.Uid,
			"access_level": strconv.Itoa(gitlabLevel(role)),
		}).
		Post(de.api + "/" + categ + "/{pid}/members")

	if err != nil {
		tools.Error("Creer role gitlab %v", err)
		return err
	}
	if resp.StatusCode() == 201 { // Created)
		return nil
	}
	tools.Error("Creer role gitlab %s", resp.String())
	return errors.New(resp.String())
}

func (de *DestGitlab) UpdateRole(prj *obj.Project, user *obj.User, role string) error {

	if user.Uid == "1" {
		tools.Error("Mise à jour membre gitlab { Cannot update root member }")
		return errors.New("Cannot update root member")
	}
	categ := "groups"
	if strings.HasSuffix(prj.Identifiant, ".git") {
		categ = "projects"
	}

	// M%ise à jour un membre
	resp, err := de.glab.R().
		SetPathParams(map[string]string{
			"pid": prj.Pid,
			"uid": user.Uid,
		}).
		SetBody(map[string]string{
			"access_level": strconv.Itoa(gitlabLevel(role)),
		}).
		Put(de.api + "/" + categ + "/{pid}/members/{uid}")

	if err != nil {
		tools.Error("Mise à jour membre gitlab %v", err)
		return err
	}
	if resp.StatusCode() == 200 { // Ok
		return nil
	}
	tools.Error("Mise à jour membre gitlab %s", resp.String())
	return errors.New(resp.String())

}

func (de *DestGitlab) DeleteRole(prj *obj.Project, user *obj.User) error {

	if user.Uid == "1" {
		tools.Error("Supprimer membre gitlab { Cannot remove root member }")
		return errors.New("Cannot remove root member")
	}
	categ := "groups"
	if strings.HasSuffix(prj.Identifiant, ".git") {
		categ = "projects"
	}

	// Supprimer un membre
	resp, err := de.glab.R().
		SetPathParams(map[string]string{
			"pid": prj.Pid,
			"uid": user.Uid,
		}).
		Delete(de.api + "/" + categ + "/{pid}/members/{uid}")

	if err != nil {
		tools.Error("Supprimer utilisateur gitlab %v", err)
		return err
	}
	if resp.StatusCode() == 204 { // No content , deleted
		return nil
	}
	tools.Error("Supprimer utilisateur gitlab %s", resp.String())
	return errors.New(resp.String())
}

// gitlab users methodes

func (de *DestGitlab) SearchUser(ident string) *obj.User {

	// Table de la réponse gitlab
	var result []struct {
		Id       int    `json:"id"`
		Username string `json:"username"`
		Name     string `json:"name"`
		Email    string `json:"email"`
		State    string `json:"state"`
	}

	// Chercher les utilisateurs  GET /users
	resp, err := de.glab.R().
		SetPathParams(map[string]string{
			"username": ident, // ou morceau
		}).
		SetResult(&result).
		Get(de.api + "/users?search={username}")

	if err != nil {
		tools.Error("Recherche utilisateur gitlab %v", err)
		return nil
	}
	if resp.StatusCode() == 200 { // Search ok
		var user *obj.User
		// Conversion en rendu
		for _, p := range result {
			roles := ""
			// roles = disabled si inactif
			if p.State == "blocked" {
				roles = "disabled"
			}
			if user != nil {
				tools.Warn("Recherche utilisateur gitlab multiple")
				return nil
			}
			if p.Username == ident {
				user = obj.NewUser(strconv.Itoa(p.Id), p.Username, "", p.Name, p.Email, roles)
			}
		}
		return user
	}
	tools.Error("Recherche utilisateur gitlab %s", resp.String())
	return nil
}

func (de *DestGitlab) CreateUser(user *obj.User) error {

	// Réponse gitlab
	var result struct {
		Id       int    `json:"id"`
		Username string `json:"username"`
	}

	// User has property external
	hasExternal := strings.Contains(user.Roles, "external")

	// Creer un utilisateur  POST /users
	resp, err := de.glab.R().
		SetBody(map[string]any{
			"username":              user.Identifiant,
			"name":                  user.NomComplet,
			"email":                 user.AdresseMail,
			"force_random_password": true,
			"external":              hasExternal,
		}).
		SetResult(&result).
		Post(de.api + "/users")

	if err != nil {
		tools.Error("Creer utilisateur gitlab %v", err)
		return err
	}
	if resp.StatusCode() == 201 { // Created
		if user.Identifiant == result.Username {
			user.Uid = strconv.Itoa(result.Id)
			return nil
		}
	}
	tools.Error("Creer utilisateur gitlab %s", resp.String())
	return errors.New(resp.String())
}

func (de *DestGitlab) UpdateUser(user *obj.User) error {

	// Mettre à jour l'email utilisateur
	resp, err := de.glab.R().
		SetPathParams(map[string]string{
			"id": user.Uid,
		}).
		SetBody(map[string]string{
			"email": user.AdresseMail,
		}).
		Post(de.api + "/users/{id}/emails")

	if err != nil {
		tools.Error("Mise à jour utilisateur email gitlab %v", err)
	}
	if resp.StatusCode() > 210 { // ok
		tools.Error("Mise à jour utilisateur email gitlab")
	}

	// Mettre à jour un utilisateur  PUT /users
	resp, err = de.glab.R().
		SetPathParams(map[string]string{
			"id": user.Uid,
		}).
		SetBody(map[string]string{
			"username": user.Identifiant,
			"name":     user.NomComplet,
			"email":    user.AdresseMail,
			"state":    "active",
		}).
		Put(de.api + "/users/{id}")

	if err != nil {
		tools.Error("Mise à jour utilisateur gitlab %v", err)
		return err
	}
	if resp.StatusCode() == 200 { // ok
		return nil
	}
	tools.Error("Mise à jour utilisateur gitlab %s", resp.String())
	return errors.New(resp.String())
}

func (de *DestGitlab) DeleteUser(user *obj.User) error {

	if user.Uid == "1" || user.Identifiant == "root" {
		tools.Error("Supprimer utilisateur gitlab { Cannot remove root user }")
		return errors.New("Cannot remove root user")
	}
	// Supprimer un utilisateur  DELETE /users  (but not his contributions !)
	resp, err := de.glab.R().
		SetPathParams(map[string]string{
			"id": user.Uid,
		}).
		Delete(de.api + "/users/{id}")

	if err != nil {
		tools.Error("Supprimer utilisateur gitlab %v", err)
		return err
	}
	if resp.StatusCode() == 204 { // No content , deleted
		return nil
	}
	tools.Error("Supprimer utilisateur gitlab %s", resp.String())
	return errors.New(resp.String())
}

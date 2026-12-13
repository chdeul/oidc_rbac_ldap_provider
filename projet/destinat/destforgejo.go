package destinat

import (
	"errors"
	"fmt"
	obj "main/objets"
	"main/tools"
	"maps"
	"slices"
	"strconv"
	"strings"

	"resty.dev/v3"
)

// Authorization: Bearer <token_oauth_admin>
// https://forgejo.example.com/api/v1/orgs

type DestForgejo struct {
	cfg  *tools.DestCfg
	frjo *resty.Client
	api  string
}

func (de *DestForgejo) Name() string {
	return "forgejo"
}

func NewDestForgejo() (*DestForgejo, error) {

	// Charge la configuration
	cfg := tools.Cfg.Dest["forgejo"]
	if tools.Check(cfg) {
		// cree le client d'API Rest forgejo
		client := resty.New().SetDebug(false)
		client.SetAuthToken(cfg.TokenPasswd)

		// Trust forgejo cert if any
		client.SetTLSClientConfig(tools.LoadTrustedCertFiles())

		// Memorize configuration
		dest := DestForgejo{cfg: &cfg, frjo: client}
		dest.api = dest.cfg.BaseUrl + dest.cfg.IdentAccess
		return &dest, nil
	}
	return nil, nil
}

func (de *DestForgejo) Close() {
	if de.cfg != nil {
		de.frjo.Close()
		de.cfg = nil
	}
}

// in order  Roles / Levels Forgejo : Teams
var roles = []string{"Owner", "Maintainer", "Developer", "Reporter", "Guest"}

var units = []string{
	"repo.wiki",
	"repo.ext_wiki",
	"repo.issues",
	"repo.ext_issues",
	"repo.projects",
	"repo.code",
	"repo.pulls",
	"repo.actions",
	"repo.releases",
	"repo.packages",
}

var guest_maps = map[string]string{
	"repo.wiki":       "read",
	"repo.ext_wiki":   "read",
	"repo.issues":     "read",
	"repo.ext_issues": "read",
	"repo.projects":   "read",
	"repo.code":       "none",
	"repo.pulls":      "none",
	"repo.actions":    "none",
	"repo.releases":   "read",
	"repo.packages":   "none",
}

var reporter_maps = map[string]string{
	"repo.wiki":       "write",
	"repo.ext_wiki":   "read",
	"repo.issues":     "write",
	"repo.ext_issues": "read",
	"repo.projects":   "write",
	"repo.code":       "none",
	"repo.pulls":      "none",
	"repo.actions":    "none",
	"repo.releases":   "read",
	"repo.packages":   "none",
}

var developer_maps = map[string]string{
	"repo.wiki":       "write",
	"repo.ext_wiki":   "read",
	"repo.issues":     "write",
	"repo.ext_issues": "read",
	"repo.projects":   "write",
	"repo.code":       "write",
	"repo.pulls":      "write",
	"repo.actions":    "write",
	"repo.releases":   "read",
	"repo.packages":   "read",
}

var maintainer_maps = map[string]string{
	"repo.wiki":       "write",
	"repo.ext_wiki":   "read",
	"repo.issues":     "write",
	"repo.ext_issues": "read",
	"repo.projects":   "write",
	"repo.code":       "write",
	"repo.pulls":      "write",
	"repo.actions":    "write",
	"repo.releases":   "write",
	"repo.packages":   "write",
}

// owner_maps : admin, predefinie, can create repo

func (de *DestForgejo) SearchProject(projet string) *obj.Project {

	// Table de la réponse forgejo
	var result struct {
		Id          int    `json:"id"`
		Name        string `json:"name"`
		FullName    string `json:"full_name"`
		Description string `json:"description"`
		Visibilite  string `json:"visibility"`
		Private     bool   `json:"private"`
	}
	org, repo := orgRepo(projet)

	// Chercher l'org
	resp, err := de.frjo.R().
		SetPathParam("org", org).
		SetResult(&result).
		Get(de.api + "/orgs/{org}")

	if err != nil {
		tools.Error("Recherche projet forgejo %v", err)
		return nil
	}
	if resp.StatusCode() != 200 { // ok
		tools.Debug("Recherche projet forgejo %s", resp.String())
		return nil
	}
	visibilite := result.Visibilite
	if visibilite == "limited" {
		visibilite = "internal"
	}

	// Chercher le depot
	if repo != "" {

		resp, err = de.frjo.R().
			SetPathParam("org_repo", projet).
			SetResult(&result).
			Get(de.api + "/repos/{org_repo}")

		if err != nil {
			tools.Error("Recherche projet forgejo %v", err)
			return nil
		}
	}

	// Conversion
	var prj *obj.Project
	if resp.StatusCode() == 200 { // Search ok
		if result.Private {
			visibilite = "private"
		}
		prj = obj.NewProject(strconv.Itoa(result.Id), projet, result.FullName, result.Description, visibilite)
	} else {
		tools.Debug("Recherche projet forgejo %s", resp.String())
	}
	return prj
}

func (de *DestForgejo) CreateProject(prj *obj.Project) error {

	// org,    ou  depot dans une org
	// teams,  ou  teams-depot   pour chacun des 5 roles
	var result struct {
		Id int `json:"id"`
	}
	visibilite := orgVisibilite(prj.Visibilite)

	org, repo := orgRepo(prj.Identifiant)
	if repo == "" {

		resp, err := de.frjo.R().
			SetBody(map[string]any{
				"username":    org,
				"full_name":   prj.NomComplet,
				"description": prj.Description,
				"visibility":  visibilite,
			}).
			SetResult(&result).
			Post(de.api + "/orgs")

		if err != nil {
			tools.Error("Create project forgejo %v", err)
			return err
		}
		if resp.StatusCode() > 210 { // ok
			tools.Error("Create project forgejo %s", resp.String())
			return fmt.Errorf("Create failed")
		}

	} else {

		// get parent
		resp, err := de.frjo.R().
			SetPathParam("org", org).
			SetResult(&result).
			Get(de.api + "/orgs/{org}")

		// If not exist cree parent
		if err == nil && resp.StatusCode() >= 400 {

			resp, err := de.frjo.R().
				SetBody(map[string]any{
					"username":    org,
					"full_name":   prj.NomComplet,
					"description": prj.Description,
					"visibility":  visibilite,
				}).
				SetResult(&result).
				Post(de.api + "/orgs")

			if err != nil {
				tools.Error("Create project forgejo %v", err)
				return err
			}
			if resp.StatusCode() > 210 {
				tools.Error("Create project forgejo %s", resp.String())
				return fmt.Errorf("Create failed")
			}
		}
		resp, err = de.frjo.R().
			SetPathParam("org", org).
			SetBody(map[string]any{
				"name":        repo,
				"description": prj.Description,
				"private":     (visibilite == "private"),
				"auto_init":   true,
			}).
			SetResult(&result).
			Post(de.api + "/orgs/{org}/repos")

		if err != nil {
			tools.Error("Create project forgejo %v", err)
			return err
		}
		if resp.StatusCode() > 210 { // ok
			tools.Error("Create project forgejo %s", resp.String())
			return fmt.Errorf("Create failed")
		}
	}
	prj.Pid = strconv.Itoa(result.Id)
	return de.createTeams(org, repo)
}

func (de *DestForgejo) UpdateProject(prj *obj.Project) error {

	org, repo := orgRepo(prj.Identifiant)
	visibilite := orgVisibilite(prj.Visibilite)

	if repo == "" {
		resp, err := de.frjo.R().
			SetPathParam("org", org).
			SetBody(map[string]any{
				"full_name":   prj.NomComplet,
				"description": prj.Description,
				"visibility":  visibilite,
			}).
			Patch(de.api + "/orgs/{org}")

		if err != nil {
			tools.Error("Update project forgejo %v", err)
			return err
		}
		if resp.StatusCode() != 200 { // Search ok
			tools.Error("Update project forgejo %s", resp.String())
			return fmt.Errorf("Update failed")
		}
	} else {
		resp, err := de.frjo.R().
			SetPathParam("org_repo", prj.Identifiant).
			SetBody(map[string]any{
				"description": prj.Description,
				"private":     (visibilite == "private"),
			}).
			Patch(de.api + "/repos/{org_repo}")

		if err != nil {
			tools.Error("Update project forgejo %v", err)
			return err
		}
		if resp.StatusCode() != 200 { // Search ok
			tools.Error("Update project forgejo %s", resp.String())
			return fmt.Errorf("Update failed")
		}
	}
	return nil
}

func (de *DestForgejo) DeleteProject(prj *obj.Project) error {

	org, repo := orgRepo(prj.Identifiant)
	// Detruit un repo
	if repo != "" {
		tids := de.searchTeams(org, repo, false)
		// Detruit les teams du repo
		for _, tid := range tids {
			if tid == "" {
				continue
			}
			// Detruit la team
			resp, err := de.frjo.R().
				SetPathParam("tid", tid).
				Delete(de.api + "/teams/{tid}")
			if err != nil {
				tools.Error("Delete team project forgejo %v", err)
				return err
			}
			if resp.StatusCode() > 210 { // ok
				return tools.Error("Delete team project forgejo %s", resp.String())
			}
		}
		// Detruit le repo
		resp, err := de.frjo.R().
			SetPathParam("org_repo", prj.Identifiant).
			Delete(de.api + "/repos/{org_repo}")

		if err != nil {
			return tools.Error("Delete project forgejo %v", err)
		}
		if resp.StatusCode() > 210 { // ok
			return tools.Error("Delete project forgejo %s", resp.String())
		}
		// Ne detruit pas l'org parent !
		return nil
	}
	// Detruit une org
	// Ne detruit pas les dépots enfants : doit etre fait avant !
	resp, err := de.frjo.R().
		SetPathParam("org_repo", prj.Identifiant).
		Delete(de.api + "/orgs/{org_repo}")

	if err != nil {
		tools.Error("Delete project forgejo %v", err)
		return err
	}
	if resp.StatusCode() > 210 { // ok
		return tools.Error("Delete project forgejo %s", resp.String())
	}
	return nil
}

// Methodes d'interface

func (de *DestForgejo) SearchUsersRole(prj *obj.Project) []*obj.User {

	org, repo := orgRepo(prj.Identifiant)
	tids := de.searchTeams(org, repo, true) // all teams in org

	// Table de la réponse forgejo
	var result []struct {
		Id       int    `json:"id"`
		Username string `json:"login"`
		Fullname string `json:"full_name"`
		Email    string `json:"email"`
		Active   bool   `json:"active"`
	}

	// Creer les users selon leur username
	users := map[string]*obj.User{}

	// Pour chaque team
	for i, tid := range tids {
		if tid == "" {
			continue
		}
		// Search Membres
		resp, err := de.frjo.R().
			SetPathParam("tid", tid).
			SetResult(&result).
			Get(de.api + "/teams/{tid}/members")

		if err != nil {
			tools.Error("Get role forgejo %v", err)
			return nil
		}
		// Role de cette team
		role := "Custom"
		if i < len(roles) {
			role = roles[i]
		}
		if resp.StatusCode() == 200 { // Search ok

			// Pour chaque membre
			for _, r := range result {

				// Deja? trouvé dans une autre team
				u := users[r.Username]
				if u == nil {
					// Le cree
					u := new(obj.User)
					u.Uid = strconv.Itoa(r.Id)
					u.Identifiant = r.Username
					u.NomComplet = r.Fullname
					u.AdresseMail = r.Email
					u.Roles = role
					// L'ajoute
					users[u.Identifiant] = u
				} else if u.Roles == "Custom" {
					// Role trouvé
					u.Roles = role
				}
			}
		}
	}
	// Map to slice
	return slices.Collect(maps.Values(users))
}

func (de *DestForgejo) GetRole(prj *obj.Project, user *obj.User) string {

	org, repo := orgRepo(prj.Identifiant)
	tids := de.searchTeams(org, repo, false)
	for i, r := range roles {
		if tids[i] == "" {
			continue
		}
		// Appartient-il à ce role
		resp, err := de.frjo.R().
			SetPathParams(map[string]string{"tid": tids[i], "ident": user.Identifiant}).
			Get(de.api + "/teams/{tid}/members/{ident}")

		if err != nil {
			tools.Error("Get role forgejo %v", err)
			return ""
		}
		if resp.StatusCode() == 200 { // ok
			return r
		}
	}
	return ""
}

func (de *DestForgejo) CreateRole(prj *obj.Project, user *obj.User, role string) error {

	org, repo := orgRepo(prj.Identifiant)
	tids := de.searchTeams(org, repo, false)
	for i, r := range roles {
		if r == role && tids[i] != "" {
			// Creer un role
			resp, err := de.frjo.R().
				SetPathParams(map[string]string{"tid": tids[i], "ident": user.Identifiant}).
				Put(de.api + "/teams/{tid}/members/{ident}")

			if err != nil {
				tools.Error("Creer role forgejo %v", err)
				return err
			}
			if resp.StatusCode() == 204 {
				return nil
			}
		}
	}
	return tools.Error("Creer role forgejo")
}

func (de *DestForgejo) UpdateRole(prj *obj.Project, user *obj.User, role string) error {

	err := de.DeleteRole(prj, user)
	if err == nil {
		return de.CreateRole(prj, user, role)
	}
	return err
}

func (de *DestForgejo) DeleteRole(prj *obj.Project, user *obj.User) error {

	org, repo := orgRepo(prj.Identifiant)
	tids := de.searchTeams(org, repo, false)

	for _, tid := range tids {
		if tid == "" {
			continue
		}
		// Supprimer un role
		resp, err := de.frjo.R().
			SetPathParams(map[string]string{"tid": tid, "ident": user.Identifiant}).
			Delete(de.api + "/teams/{tid}/members/{ident}")

		if err != nil {
			tools.Error("Supprimer utilisateur forgejo %v", err)
			return err
		}
		if resp.StatusCode() != 204 { // No content , deleted
			tools.Error("Supprimer utilisateur forgejo %s", resp.String())
			return errors.New(resp.String())
		}
	}
	return nil
}

// forgejo users methodes

func (de *DestForgejo) SearchUser(ident string) *obj.User {

	// Table de la réponse forgejo
	var result struct {
		Id       int    `json:"id"`
		Fullname string `json:"full_name"`
		Email    string `json:"email"`
		Active   bool   `json:"active"`
	}

	// Chercher les utilisateurs  GET /users
	resp, err := de.frjo.R().
		SetPathParam("name", ident).
		SetResult(&result).
		Get(de.api + "/users/{name}")

	if err != nil {
		tools.Error("Recherche utilisateur forgejo %v", err)
		return nil
	}
	if resp.StatusCode() == 200 { // Search ok
		var user *obj.User
		// Conversion en rendu
		roles := ""
		// roles = disabled si inactif
		if !result.Active {
			roles = "disabled"
		}
		user = obj.NewUser(strconv.Itoa(result.Id), ident, "", result.Fullname, result.Email, roles)
		return user
	}
	tools.Error("Recherche utilisateur forgejo %s", resp.String())
	return nil
}

func (de *DestForgejo) CreateUser(user *obj.User) error {

	// Réponse forgejo
	var result struct {
		Id int `json:"id"`
	}
	// Creer un utilisateur  POST /users
	resp, err := de.frjo.R().
		SetBody(map[string]any{
			"username":             user.Identifiant,
			"full_name":            user.NomComplet,
			"email":                user.AdresseMail,
			"must_change_password": false,
			"password":             "@dm1nf0rg3j0",
			"visibility":           "public",
		}).
		SetResult(&result).
		Post(de.api + "/admin/users")

	if err != nil {
		tools.Error("Creer utilisateur forgejo %v", err)
		return err
	}
	if resp.StatusCode() == 201 { // Created
		user.Uid = strconv.Itoa(result.Id)
		return nil
	}
	tools.Error("Creer utilisateur forgejo %s", resp.String())
	return errors.New(resp.String())
}

func (de *DestForgejo) UpdateUser(user *obj.User) error {

	// Mettre à jour un utilisateur
	resp, err := de.frjo.R().
		SetPathParams(map[string]string{
			"name": user.Identifiant,
		}).
		SetBody(map[string]any{
			"full_name": user.NomComplet,
			"email":     user.AdresseMail,
			"active":    true,
		}).
		Patch(de.api + "/admin/users/{name}")

	if err != nil {
		tools.Error("Mise à jour utilisateur forgejo %v", err)
		return err
	}
	if resp.StatusCode() == 200 { // ok
		return nil
	}
	tools.Error("Mise à jour utilisateur forgejo %s", resp.String())
	return errors.New(resp.String())
}

func (de *DestForgejo) DeleteUser(user *obj.User) error {

	if user.Identifiant == "admin" || user.Identifiant == "administrator" {
		tools.Error("Supprimer utilisateur forgejo { Cannot remove root user }")
		return errors.New("Cannot remove root user")
	}
	// Supprimer un utilisateur  DELETE /users  (but not his contributions !)
	resp, err := de.frjo.R().
		SetPathParam("name", user.Identifiant).
		Delete(de.api + "/admin/users/{name}")

	if err != nil {
		tools.Error("Supprimer utilisateur forgejo %v", err)
		return err
	}
	if resp.StatusCode() == 204 { // No content , deleted
		return nil
	}
	tools.Error("Supprimer utilisateur forgejo %s", resp.String())
	return errors.New(resp.String())
}

// Split  organisation/repository
func orgRepo(projet string) (org, repo string) {
	path := ""
	parentPath := ""
	idx := strings.LastIndex(projet, "/")
	if idx <= 0 {
		parentPath = projet
		path = ""
	} else {
		parentPath = projet[0:idx]
		path = projet[idx+1:]
	}
	return parentPath, path
}

func orgVisibilite(visi string) string {
	visibilite := "internal"
	if visi == "internal" {
		visibilite = "limited"
	} else if visi != "" {
		visibilite = visi
	}
	return visibilite
}

func (de *DestForgejo) searchTeams(org, repo string, all bool) []string {

	// List of existing teams (roles)
	var result []struct {
		Id   int    `json:"id"`
		Name string `json:"name"`
	}
	resp, err := de.frjo.R().
		SetPathParam("org", org).
		SetResult(&result).
		Get(de.api + "/orgs/{org}/teams")

	if err != nil {
		tools.Error("Recherche teams forgejo %v", err)
		return nil
	}
	if resp.StatusCode() != 200 {
		tools.Error("Recherche teams forgejo %s", resp.String())
		return nil
	}
	tids := make([]string, len(roles))
	otids := make([]string, 1)
	for _, t := range result {
		tid := ""
		for i, r := range roles {
			// team name
			rname := r + "s"
			if repo != "" {
				rname = repo + "_" + rname
			}
			// Search Team of role
			if t.Name == rname {
				tid = strconv.Itoa(t.Id)
				tids[i] = tid
			}
		}
		if all && tid == "" {
			tid = strconv.Itoa(t.Id)
			otids = append(otids, tid)
		}
	}
	if all {
		tids = append(tids, otids...)
	}
	return tids
}

// Create teams si not already
func (de *DestForgejo) createTeams(org, repo string) error {

	// List of existing teams (roles)
	tids := de.searchTeams(org, repo, false)

	for i, r := range roles {
		tid := tids[i]
		// Create team if inexistant
		if tid == "" {
			// team permissions
			maps := maintainer_maps
			permission := "read"
			switch r {
			case "Owner":
				permission = "admin"
				maps = maintainer_maps
			case "Maintainer":
				maps = maintainer_maps
			case "Developer":
				maps = developer_maps
			case "Reporter":
				maps = reporter_maps
			default:
				maps = guest_maps
			}

			// team name
			rname := r + "s"
			if repo != "" {
				rname = repo + "_" + rname
			}
			var result struct {
				Id int `json:"id"`
			}
			resp, err := de.frjo.R().
				SetPathParam("org", org).
				SetBody(map[string]any{
					"name":                      rname,
					"includes_all_repositories": (repo == ""),
					"description":               r,
					"can_create_org_repo":       (repo == "" && r == "Owner"),
					"permission":                permission,
					"units":                     units,
					"units_map":                 maps,
				}).
				SetResult(&result).
				Post(de.api + "/orgs/{org}/teams")

			if err != nil {
				tools.Error("Creer team forgejo %v", err)
				return err
			}
			if resp.StatusCode() != 201 { // Created)
				tools.Error("Creer team forgejo %s", resp.String())
				return fmt.Errorf("create failed")
			}
			// team id
			tid = strconv.Itoa(result.Id)
		}
	}
	return nil
}

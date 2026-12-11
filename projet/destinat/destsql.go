package destinat

import (
	"database/sql"
	"fmt"
	obj "main/objets"
	"main/tools"
	"strconv"

	_ "github.com/lib/pq"
)

/*
 * Base de données SQL avec tables : projects, users, rbac
 */

// Configuration postgres
type SqlConfig struct {
	Database struct {
		Driver   string
		Host     string
		Port     string
		User     string
		Password string
		Dbname   string
	}
	// Sql requests to do dest actions
	Destination struct {
		SearchProject   string
		SearchUser      string
		CreateUser      string
		UpdateUser      string
		DeleteUser      string
		SearchUsersRole string
		GetRole         string
		CreateRole      string
		UpdateRole      string
		DeleteRole      string
	}
}

type DestSql struct {
	name string
	conn *sql.DB
	cfg  *SqlConfig
}

func (de *DestSql) Name() string {
	return de.name
}

func NewDestSql(tool string) (*DestSql, error) {

	// Charge la configuration
	var err error = fmt.Errorf("config")
	cfg := tools.Cfg.DestSql[tool]
	if tools.Check(cfg) {

		var cfgSql SqlConfig
		err = tools.LoadAnyConfig(cfg, &cfgSql)
		if tools.CheckError(err) {

			psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
				cfgSql.Database.Host, cfgSql.Database.Port, cfgSql.Database.User, cfgSql.Database.Password,
				cfgSql.Database.Dbname)

			conn, err := sql.Open(cfgSql.Database.Driver, psqlInfo)
			if tools.CheckError(err) && tools.Check(conn) {
				// Memorize configuration
				dest := DestSql{cfg: &cfgSql, conn: conn, name: tool}
				return &dest, nil
			}
		}
	}
	return nil, err
}

func (de *DestSql) Close() {
	if de.conn != nil {
		de.conn.Close()
	}
	de.cfg = nil
}

// sql projects methodes

func (de *DestSql) SearchUsersRole(prj *obj.Project) []*obj.User {

	if prj == nil {
		return nil
	}
	rows, err := de.conn.Query(de.cfg.Destination.SearchUsersRole, prj.Identifiant)
	if !tools.CheckError(err, "Dest Sql %v", err) {
		return nil
	}
	defer rows.Close()

	result := []*obj.User{}
	for rows.Next() {
		var user obj.User
		err = rows.Scan(&user.Uid, &user.Identifiant, &user.NomComplet, &user.AdresseMail, &user.Roles)
		if !tools.CheckError(err, "Dest Sql row %v", err) {
			return nil
		}
		result = append(result, &user)
	}
	if !tools.CheckError(rows.Err(), "Dest Sql next %v", rows.Err()) {
		return nil
	}
	return result
}

func (de *DestSql) SearchProject(projet string) *obj.Project {

	// Rien à chercher : retourne vide
	if projet == "" {
		return nil
	}
	rows, err := de.conn.Query(de.cfg.Destination.SearchProject, projet)
	if !tools.CheckError(err, "Dest Sql %v", err) {
		return nil
	}
	defer rows.Close()

	var result *obj.Project
	for rows.Next() {
		var prj obj.Project
		err = rows.Scan(&prj.Pid, &prj.Identifiant, &prj.NomComplet, &prj.Description)
		if !tools.CheckError(err, "Dest Sql row %v", err) {
			return nil
		}
		if tools.Check(result != nil, "Dest Sql next ") {
			return nil
		}
		result = &prj
	}
	if !tools.CheckError(rows.Err(), "Dest Sql next %v", rows.Err()) {
		return nil
	}
	return result
}

func (de *DestSql) CreateProject(prj *obj.Project) error {
	// TODO
	return nil
}

func (de *DestSql) UpdateProject(prj *obj.Project) error {
	return nil
}

func (de *DestSql) DeleteProject(prj *obj.Project) error {
	return nil
}

// sql users methodes

func (de *DestSql) SearchUser(ident string) *obj.User {

	// Rien à chercher : retourne vide
	if ident == "" {
		return nil
	}
	rows, err := de.conn.Query(de.cfg.Destination.SearchUser, ident)
	if !tools.CheckError(err, "Dest Sql %v", err) {
		return nil
	}
	defer rows.Close()

	var result *obj.User
	for rows.Next() {
		var user obj.User
		err = rows.Scan(&user.Uid, &user.Identifiant, &user.MotDePasse, &user.NomComplet, &user.AdresseMail, &user.Roles)
		if !tools.CheckError(err, "Dest Sql row %v", err) {
			return nil
		}
		if tools.Check(result != nil, "Dest Sql next ") {
			return nil
		}
		result = &user
	}
	if !tools.CheckError(rows.Err(), "Dest Sql next %v", rows.Err()) {
		return nil
	}
	return result
}

func (de *DestSql) CreateUser(user *obj.User) error {

	if user == nil {
		return nil
	}
	row, err := de.conn.Query(de.cfg.Destination.CreateUser, user.Identifiant, user.MotDePasse, user.NomComplet, user.AdresseMail)
	if !tools.CheckError(err, "Dest Sql %v", err) {
		return err
	}
	defer row.Close()

	if row.Next() {
		var id int
		err = row.Scan(&id)
		if !tools.CheckError(err, "Dest Sql row %v", err) {
			return err
		}
		user.Uid = strconv.Itoa(id)
	}
	err = row.Err()
	tools.CheckError(err, "Dest Sql next %v", err)
	return err
}

func (de *DestSql) UpdateUser(user *obj.User) error {

	if user == nil {
		return nil
	}
	_, err := de.conn.Query(de.cfg.Destination.UpdateUser, user.Identifiant, user.NomComplet, user.AdresseMail)
	if !tools.CheckError(err, "Dest Sql %v", err) {
		return err
	}
	return nil
}

func (de *DestSql) DeleteUser(user *obj.User) error {
	if user == nil {
		return nil
	}
	_, err := de.conn.Query(de.cfg.Destination.DeleteUser, user.Identifiant)
	if !tools.CheckError(err, "Dest Sql %v", err) {
		return err
	}
	return nil
}

// Sql role methodes

func (de *DestSql) GetRole(prj *obj.Project, user *obj.User) string {

	if user == nil || prj == nil {
		return ""
	}
	row, err := de.conn.Query(de.cfg.Destination.GetRole, prj.Identifiant, user.Identifiant)
	if !tools.CheckError(err, "Dest Sql %v", err) {
		return ""
	}
	defer row.Close()

	var role string
	if row.Next() {
		err = row.Scan(&role)
		if !tools.CheckError(err, "Dest Sql row %v", err) {
			return ""
		}
	}
	err = row.Err()
	tools.CheckError(err, "Dest Sql next %v", err)
	return role

}

func (de *DestSql) CreateRole(prj *obj.Project, user *obj.User, role string) error {
	if user == nil || prj == nil || role == "" {
		return nil
	}
	_, err := de.conn.Query(de.cfg.Destination.CreateRole, prj.Identifiant, user.Identifiant, role)
	if !tools.CheckError(err, "Dest Sql %v", err) {
		return err
	}
	return nil
}

func (de *DestSql) UpdateRole(prj *obj.Project, user *obj.User, role string) error {
	if user == nil || prj == nil || role == "" {
		return nil
	}
	_, err := de.conn.Query(de.cfg.Destination.UpdateRole, prj.Identifiant, user.Identifiant, role)
	if !tools.CheckError(err, "Dest Sql %v", err) {
		return err
	}
	return nil
}

func (de *DestSql) DeleteRole(prj *obj.Project, user *obj.User) error {
	if user == nil || prj == nil {
		return nil
	}
	_, err := de.conn.Query(de.cfg.Destination.DeleteRole, prj.Identifiant, user.Identifiant)
	if !tools.CheckError(err, "Dest Sql %v", err) {
		return err
	}
	return nil
}

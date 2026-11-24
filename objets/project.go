package obj

type Project struct {
	Pid         string
	Identifiant string
	NomComplet  string
	Description string
	Visibilite  string // public private internal
}

func NewProject(id, ident, nom, desc, visi string) *Project {
	return &Project{Pid: id, Identifiant: ident, NomComplet: nom, Description: desc, Visibilite: visi}
}

func MapToProject(val any) *Project {

	var obj Project
	m, ok := val.(map[string]any)
	if ok {
		if v, o := m["Pid"].(string); o {
			obj.Pid = v
		}
		if v, o := m["Identifiant"].(string); o {
			obj.Identifiant = v
		}
		if v, o := m["NomComplet"].(string); o {
			obj.NomComplet = v
		}
		if v, o := m["Description"].(string); o {
			obj.Description = v
		}
		if v, o := m["Visibilite"].(string); o {
			obj.Visibilite = v
		}
	}
	return &obj
}

func MapToProjects(val any) []*Project {

	t, ok := val.([]map[string]any)
	if !ok {
		return nil
	}
	// Allocation Tableau résultat
	tab := make([]*Project, len(t))
	for i, te := range t {
		tab[i] = MapToProject(te)
	}
	return tab
}

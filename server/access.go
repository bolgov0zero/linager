package server

import (
	"net/http"
	"strings"

	"github.com/bolgov0zero/linager/server/store"
)

// Who may call what. Every authenticated route is registered with a rule (see Admin.route), so a new route
// cannot be added without saying who may use it; a test walks the whole table.
//
//	any         any signed-in user (own profile, own dashboard, lists the handler filters itself)
//	admin       administrators only
//	srv         any role, on a server the user may see (the overview and the metrics)
//	srv:page    like srv, but not for an operator without the Devices section (the history of the metrics)
//	srv:<mod>   administrators, and operators who were given the module, on a server they may see
//	            (srv:a|b: operators who were given any of the modules)
//	srv:admin   administrators only, on a server of the path (delete, reboot, move to a group)
//	mod:<mod>   administrators and operators who were given the module (not tied to a server)
//
// The auditor only reaches "any" and "srv" routes, which are reads or the own data of the user.

// OperatorModules are the agent modules that can be given to an operator, in display order.
var OperatorModules = []string{"terminal", "desktop", "assistant", "assistant_view", "files", "services", "apt", "processes", "programs", "logs", "disk", "network", "firewall", "security", "users", "docker", "virt", "quicksupport"}

// RootModules give the access of root on the host, whatever the panel forbids elsewhere.
var RootModules = []string{"terminal", "desktop", "assistant", "files", "network", "firewall", "security", "users", "docker", "virt", "quicksupport"}

// ConnectionModules are the ways to connect to a device: an operator is given at least one of them.
var ConnectionModules = []string{"terminal", "desktop", "assistant", "assistant_view"}

// ConsoleModules are the modules that can be reached from the Console: all that an operator without the Devices section can be
// given. "quicksupport" is not a module of a device, its computers stand in the Console.
var ConsoleModules = []string{"terminal", "desktop", "assistant", "assistant_view", "files", "processes", "services", "users", "quicksupport"}

type routeInfo struct {
	Pattern string
	Spec    string
}

func validModule(m string) bool {
	for _, x := range OperatorModules {
		if x == m {
			return true
		}
	}
	return false
}

// route registers an authenticated route with its access rule.
func (a *Admin) route(mux *http.ServeMux, pattern, spec string, h func(http.ResponseWriter, *http.Request, *store.User)) {
	a.routes = append(a.routes, routeInfo{pattern, spec})
	mux.HandleFunc(pattern, a.auth(a.guard(spec, h)))
}

func (a *Admin) guard(spec string, next func(http.ResponseWriter, *http.Request, *store.User)) func(http.ResponseWriter, *http.Request, *store.User) {
	kind, mod, _ := strings.Cut(spec, ":")
	return func(w http.ResponseWriter, r *http.Request, u *store.User) {
		if c := a.qsOfPath(r); c != nil {
			a.guardQS(w, r, u, c, next)
			return
		}
		if u.Role == store.RoleAdmin || kind == "any" {
			next(w, r, u)
			return
		}
		switch kind {
		case "srv":
			if mod == "admin" {
				jsonErr(w, http.StatusForbidden, "forbidden")
				return
			}
			if !a.serverVisible(r, u) {
				jsonErr(w, http.StatusNotFound, "server not found") // a server the user may not see does not exist for them
				return
			}
			if mod == "page" {
				if !a.devicesOpen(r, u) {
					jsonErr(w, http.StatusForbidden, "forbidden")
					return
				}
			} else if mod != "" && !a.anyModuleOpen(r, u, mod) {
				jsonErr(w, http.StatusForbidden, "forbidden")
				return
			}
			next(w, r, u)
		case "mod":
			if !a.moduleOpen(r, u, mod) {
				jsonErr(w, http.StatusForbidden, "forbidden")
				return
			}
			next(w, r, u)
		default: // "admin"
			jsonErr(w, http.StatusForbidden, "forbidden")
		}
	}
}

// serverVisible reports whether the user may see the server of the path.
func (a *Admin) serverVisible(r *http.Request, u *store.User) bool {
	if u.Role == store.RoleAdmin {
		return true
	}
	ok, err := a.DB.ServerAllowed(r.Context(), u.ID, r.PathValue("id"))
	return err == nil && ok
}

// devicesOpen reports whether the user has the Devices section.
func (a *Admin) devicesOpen(r *http.Request, u *store.User) bool {
	if u.Role != store.RoleOperator || qsOf(r) != nil {
		return true
	}
	on, err := a.DB.DevicesSection(r.Context(), u.ID)
	return err == nil && on
}

// moduleOpen reports whether the user may use an agent module: administrators always, operators when they
// were given it, auditors never.
func (a *Admin) moduleOpen(r *http.Request, u *store.User, module string) bool {
	if qsOf(r) != nil {
		return true // the right to the computer was checked by guardQS, which lets only the routes of Quick Support through
	}
	switch u.Role {
	case store.RoleAdmin:
		return true
	case store.RoleOperator:
		ok, err := a.DB.ModuleAllowed(r.Context(), u.ID, module)
		return err == nil && ok
	}
	return false
}

// anyModuleOpen is moduleOpen for a rule that names several modules separated by "|": one of them is enough.
func (a *Admin) anyModuleOpen(r *http.Request, u *store.User, modules string) bool {
	for _, m := range strings.Split(modules, "|") {
		if a.moduleOpen(r, u, m) {
			return true
		}
	}
	return false
}

// streamModule is the agent module a stream of the given kind belongs to.
func streamModule(kind string) string {
	switch {
	case kind == "terminal", kind == "logs", kind == "apt":
		return kind
	case kind == "winupdate":
		return "apt" // Windows Update is the updates right of the operator
	case strings.HasPrefix(kind, "docker-"):
		return "docker"
	case kind == "f2b-install":
		return "security"
	}
	return ""
}

// visibleServers returns the ids of the servers the user may see (nil for an administrator: all of them).
func (a *Admin) visibleServers(r *http.Request, u *store.User) (map[string]bool, error) {
	if u.Role == store.RoleAdmin {
		return nil, nil
	}
	return a.DB.AllowedServerIDs(r.Context(), u.ID)
}

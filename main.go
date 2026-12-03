package main

import (
	"embed"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"net/netip"
	"os/exec"
	"strconv"
	"strings"
)

type AccessPoint struct {
	SSID     string
	Signal   int
	Security string
}

type WifiProfile struct {
	Name   string
	Active string
	UUID   string
	Type   string
}

type WifiStatus struct {
	State      string
	Connection string
}

var (
	//go:embed static
	staticFS embed.FS

	//go:embed resources
	res   embed.FS
	pages = map[string]string{
		"/": "resources/index.html",
	}

	Networks         []AccessPoint
	Profiles         map[string]WifiProfile
	ActiveConnection WifiProfile
)

func connectProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	uuid := r.PostFormValue("uuid")
	if uuid == "" {
		http.Error(w, "Missing uuid. Consider recreating profile.", http.StatusBadRequest)
		return
	}

	name := r.PostFormValue("name")
	if name == "" {
		http.Error(w, "Missing name. Consider recreating profile.", http.StatusBadRequest)
		return
	}

	if Profiles[name].UUID == uuid {
		out, err := exec.Command("sudo", "nmcli", "connection", "up", "uuid", uuid,
			"ifname", "wlan0", "--wait", "30").CombinedOutput()
		if err != nil {
			log.Printf("Connection up %s: %v: %s", uuid, err, out)
			return
		}
	} else {
		http.Error(w, "Invalid profile. Delete and recreate.", http.StatusBadRequest)
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func removeProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	uuid := r.PostFormValue("uuid")
	if uuid == "" {
		http.Error(w, "Missing uuid. Consider recreating profile.", http.StatusBadRequest)
		return
	}

	name := r.PostFormValue("name")
	if name == "" {
		http.Error(w, "Missing name. Consider recreating profile.", http.StatusBadRequest)
		return
	}

	_, ok := Profiles[name]
	if ok {
		out, err := exec.Command("sudo", "nmcli", "connection", "delete", name).CombinedOutput()
		if err != nil {
			log.Printf("Profile deleted %s: %v: %s", uuid, err, out)
			return
		}

		getWifiProfiles()
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func connectWifi(w http.ResponseWriter, r *http.Request) {
	idx, err := strconv.Atoi(r.PostFormValue("net-index"))
	if err != nil || idx < 0 || idx >= len(Networks) {
		http.Error(w, "pick a network", http.StatusBadRequest)
		return
	}
	log.Println("IDX value: ", Networks[idx])
	ssid := Networks[idx].SSID

	existingProfile, ok := Profiles[ssid]
	var cmd *exec.Cmd
	if ok {
		cmd = exec.Command("sudo", "nmcli", "connection", "up", "uuid", existingProfile.UUID, "ifname", "wlan0")
	} else {
		psk := r.PostFormValue("psk")
		cmd = exec.Command("sudo", "nmcli", "device", "wifi", "connect", ssid, "password", psk, "ifname", "wlan0")
	}
	log.Printf("Connecting to %s...", ssid)
	stdout, err := cmd.Output()
	if err != nil {
		log.Println(err.Error())
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
	log.Println(string(stdout))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func getWifiProfiles() {
	cmd := exec.Command("sudo", "nmcli", "-t", "-f", "NAME,ACTIVE,UUID,TYPE", "connection", "show")
	stdout, err := cmd.Output()
	if err != nil {
		log.Println(err.Error())
	} else {
		log.Println(string(stdout))
	}
	temp := strings.Split(string(stdout), "\n")
	Profiles = map[string]WifiProfile{}
	for _, profile := range temp {
		values := strings.Split(profile, ":")
		if len(values) == 4 && values[3] == "802-11-wireless" {
			profile := WifiProfile{
				Name:   values[0],
				Active: values[1],
				UUID:   values[2],
				Type:   values[3],
			}
			Profiles[profile.Name] = profile
			if profile.Active == "yes" {
				ActiveConnection = Profiles[values[0]]
			}
		}
	}
	log.Println(Profiles)
}

func scanWifi(w http.ResponseWriter, r *http.Request) {
	log.Println("Scanning for wifi networks...")
	cmd := exec.Command("sudo", "nmcli", "-t", "-f", "SSID,Signal,Security", "device", "wifi", "list")
	stdout, err := cmd.Output()
	if err != nil {
		log.Println(err.Error())
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}

	log.Println(string(stdout))
	temp := strings.Split(string(stdout), "\n")
	Networks = []AccessPoint{}
	for _, line := range temp {
		values := strings.Split(line, ":")
		if len(values) == 3 {
			signal, _ := strconv.Atoi(values[1])
			Networks = append(Networks, AccessPoint{
				SSID:     values[0],
				Signal:   signal,
				Security: values[2],
			})
		}
	}
	log.Println(Networks)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func indexHandler(w http.ResponseWriter, r *http.Request, tpl *template.Template) {
	data := map[string]interface{}{
		"userAgent": r.UserAgent(),
		"Title":     "Wifi Config",
		"Body":      "Some day, stuff will go here",
		"Networks":  Networks,
		"Profiles":  Profiles,
		"Active":    ActiveConnection,
	}

	w.WriteHeader(http.StatusOK)
	if err := tpl.Execute(w, data); err != nil {
		return
	}
}

func makeHandler(fn func(http.ResponseWriter, *http.Request, *template.Template)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, ok := pages[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		tpl, err := template.ParseFS(res, page)
		if err != nil {
			log.Printf("page %s not found in pages cache...", r.RequestURI)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fn(w, r, tpl)
	}
}

func usb0Addr() (string, error) {
	iface, err := net.InterfaceByName("usb0")
	if err != nil {
		return "", err
	}

	addrs, err := iface.Addrs()
	if err != nil {
		return "", err
	}

	for _, a := range addrs {
		p, err := netip.ParsePrefix(a.String())
		if err != nil {
			continue
		}
		if p.Addr().Is4() {
			return p.Addr().String(), nil
		}
	}
	return "", fmt.Errorf("no IPv4 address on usb0")
}

func main() {
	getWifiProfiles()

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServerFS(staticFS))
	mux.HandleFunc("GET /", makeHandler(indexHandler))
	mux.HandleFunc("POST /scan", scanWifi)
	mux.HandleFunc("POST /connect", connectWifi)
	mux.HandleFunc("POST /profile-connect", connectProfile)
	mux.HandleFunc("POST /profile-remove", removeProfile)

	ip, err := usb0Addr()
	if err != nil {
		log.Fatal(err)
	}

	ln, err := net.Listen("tcp", net.JoinHostPort(ip, "8080"))
	if err != nil {
		log.Fatal(err)
	}
	log.Fatal(http.Serve(ln, mux))
}

package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

// Chaque chemin que le routeur de l'interface reconnaît (ui/src/lib/route.ts) doit renvoyer la page : sinon un rechargement ou un
// lien direct tombe sur un 404.
func TestPageRoutesMatchUI(t *testing.T) {
	src, err := os.ReadFile("ui/src/lib/route.ts")
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	routesStatic(mux)
	for _, values := range seen(t, regexp.MustCompile(`(?:pathname === |pathname\.startsWith\(|isSectionOrBelow\()"(/[^"]*)"`).FindAllStringSubmatch(string(src), -1)) {
		path := values[1]
		if path[len(path)-1] == '/' {
			path += "x"
		}
		_, pat := mux.Handler(httptest.NewRequest("GET", path, nil))
		if pat == "" || pat == "GET /{$}" {
			t.Errorf("%s : pas servi par l'interface", path)
		}
	}
}

func seen(t *testing.T, valuesList [][]string) [][]string {
	if len(valuesList) < 10 {
		t.Fatalf("route.ts : %d chemins reconnus, l'expression ne suit plus le fichier", len(valuesList))
	}
	return valuesList
}

// Un dossier de ressources ne se liste pas ; ses fichiers restent servis.
func TestStaticNoDirListing(t *testing.T) {
	mux := http.NewServeMux()
	routesStatic(mux)
	get := func(path string) int {
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, httptest.NewRequest("GET", path, nil))
		return recorder.Code
	}
	for _, path := range []string{"/assets/", "/icons/"} {
		if counter := get(path); counter != http.StatusNotFound {
			t.Errorf("%s : %d", path, counter)
		}
	}
	if counter := get("/icons/icon-192.png"); counter != http.StatusOK {
		t.Errorf("fichier d'icône : %d", counter)
	}
}

// La page de l'interface interdit les plugins (object) et n'envoie de formulaire qu'à elle-même.
func TestPageInterfaceCSPInterditObjetsEtFormulairesExternes(t *testing.T) {
	mux := http.NewServeMux()
	routesStatic(mux)
	enregistreur := httptest.NewRecorder()
	mux.ServeHTTP(enregistreur, httptest.NewRequest("GET", "/", nil))
	politiqueObtenue := enregistreur.Header().Get("Content-Security-Policy")
	if !strings.Contains(politiqueObtenue, "object-src 'none'") || !strings.Contains(politiqueObtenue, "form-action 'self'") {
		t.Fatalf("CSP incomplète : %q", politiqueObtenue)
	}
}

func servePrecompressed(t *testing.T, acceptEncoding, requestPath string) *httptest.ResponseRecorder {
	t.Helper()
	dist := fstest.MapFS{
		"assets/app-1.js":    {Data: []byte("contenu brut")},
		"assets/app-1.js.gz": {Data: []byte("contenu gzip")},
		"assets/petit-2.js":  {Data: []byte("sans variante")},
	}
	request := httptest.NewRequest("GET", requestPath, nil)
	if acceptEncoding != "" {
		request.Header.Set("Accept-Encoding", acceptEncoding)
	}
	responseRecorder := httptest.NewRecorder()
	precompressed(dist, http.FileServerFS(dist)).ServeHTTP(responseRecorder, request)
	return responseRecorder
}

func TestPrecompressedSertLaVarianteGzipAuNavigateurQuiLAccepte(t *testing.T) {
	responseRecorder := servePrecompressed(t, "gzip, deflate, br", "/assets/app-1.js")

	valeursAttendues := map[string]string{
		"Content-Encoding": "gzip",
		"Content-Type":     "text/javascript; charset=utf-8",
		"Vary":             "Accept-Encoding",
	}
	for headerName, valeurAttendue := range valeursAttendues {
		if valeurObtenue := responseRecorder.Header().Get(headerName); valeurObtenue != valeurAttendue {
			t.Errorf("%s = %q, attendu %q", headerName, valeurObtenue, valeurAttendue)
		}
	}
	if valeurObtenue := responseRecorder.Body.String(); valeurObtenue != "contenu gzip" {
		t.Errorf("corps = %q, attendu la variante gzip", valeurObtenue)
	}
}

func TestPrecompressedSertLeFichierBrutSansAcceptEncoding(t *testing.T) {
	responseRecorder := servePrecompressed(t, "", "/assets/app-1.js")

	if valeurObtenue := responseRecorder.Header().Get("Content-Encoding"); valeurObtenue != "" {
		t.Errorf("Content-Encoding = %q, attendu aucun", valeurObtenue)
	}
	if valeurObtenue := responseRecorder.Body.String(); valeurObtenue != "contenu brut" {
		t.Errorf("corps = %q, attendu le fichier brut", valeurObtenue)
	}
	if valeurObtenue := responseRecorder.Header().Get("Vary"); valeurObtenue != "Accept-Encoding" {
		t.Errorf("Vary = %q : un cache partagé resservirait la mauvaise variante", valeurObtenue)
	}
}

func TestPrecompressedSertLeFichierBrutQuandLaVarianteManque(t *testing.T) {
	responseRecorder := servePrecompressed(t, "gzip", "/assets/petit-2.js")

	if valeurObtenue := responseRecorder.Header().Get("Content-Encoding"); valeurObtenue != "" {
		t.Errorf("Content-Encoding = %q, attendu aucun", valeurObtenue)
	}
	if valeurObtenue := responseRecorder.Body.String(); valeurObtenue != "sans variante" {
		t.Errorf("corps = %q, attendu le fichier brut", valeurObtenue)
	}
}

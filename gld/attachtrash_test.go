package main

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func deposerFichier(t *testing.T, nom string, age time.Duration) string {
	t.Helper()
	os.MkdirAll(imagesDir(), 0o700)
	chemin := filepath.Join(imagesDir(), nom)
	if erreur := os.WriteFile(chemin, []byte("x"), 0o600); erreur != nil {
		t.Fatal(erreur)
	}
	instant := time.Now().Add(-age)
	os.Chtimes(chemin, instant, instant)
	return chemin
}

func existe(chemin string) bool {
	_, erreur := os.Lstat(chemin)
	return erreur == nil
}

func TestSweepIndexesCitedUnprefixedFile(t *testing.T) {
	use(t.TempDir())
	chemin := deposerFichier(t, nomFichier, 25*time.Hour)
	ecrireTranscript(t, filepath.Join(root, "p", sessionA+".jsonl"), ligneCitant(nomFichier))
	indexes, _, _, erreur := sweepAttachments()
	valeurObtenue, _ := loadOwners()
	if erreur != nil || indexes != 1 || valeurObtenue[nomFichier] != sessionA || !existe(chemin) {
		t.Fatalf("indexés=%d index=%v err=%v", indexes, valeurObtenue, erreur)
	}
}

func TestSweepTrashesUncitedFileOlderThanGrace(t *testing.T) {
	use(t.TempDir())
	chemin := deposerFichier(t, nomFichier, 25*time.Hour)
	_, mis, _, erreur := sweepAttachments()
	if erreur != nil || mis != 1 || existe(chemin) || !existe(filepath.Join(orphanTrashDir(), nomFichier)) {
		t.Fatalf("mis à la corbeille=%d err=%v", mis, erreur)
	}
}

func TestSweepSkipsFileYoungerThanGrace(t *testing.T) {
	use(t.TempDir())
	chemin := deposerFichier(t, nomFichier, time.Minute)
	_, mis, _, _ := sweepAttachments()
	if mis != 0 || !existe(chemin) {
		t.Fatalf("fichier récent déplacé (%d)", mis)
	}
}

func TestSweepSkipsPrefixedFile(t *testing.T) {
	use(t.TempDir())
	chemin := deposerFichier(t, sessionA+"-"+nomFichier, 25*time.Hour)
	_, mis, _, _ := sweepAttachments()
	if mis != 0 || !existe(chemin) {
		t.Fatal("fichier préfixé déplacé")
	}
}

func TestSweepStopsOnCorruptIndex(t *testing.T) {
	use(t.TempDir())
	chemin := deposerFichier(t, nomFichier, 25*time.Hour)
	os.WriteFile(filepath.Join(imagesDir(), ownersFile), []byte("{"), 0o600)
	_, mis, _, erreur := sweepAttachments()
	if erreur != errOwnersCorrupt || mis != 0 || !existe(chemin) {
		t.Fatalf("err=%v mis=%d", erreur, mis)
	}
}

func TestSweepPurgesTrashedFileOlderThanKeep(t *testing.T) {
	use(t.TempDir())
	deposerFichier(t, nomFichier, 25*time.Hour)
	if erreur := trashOrphan(nomFichier); erreur != nil {
		t.Fatal(erreur)
	}
	ancien := strconv.FormatInt(time.Now().Add(-trashKeep-time.Hour).Unix(), 10)
	os.WriteFile(orphanStampPath(nomFichier), []byte(ancien), 0o600)
	_, _, purges, erreur := sweepAttachments()
	if erreur != nil || purges != 1 || existe(filepath.Join(orphanTrashDir(), nomFichier)) {
		t.Fatalf("purgés=%d err=%v", purges, erreur)
	}
}

func TestRestoreOrphanMovesFileBackAndSurvivesNextSweep(t *testing.T) {
	use(t.TempDir())
	chemin := deposerFichier(t, nomFichier, 25*time.Hour)
	trashOrphan(nomFichier)
	if erreur := restoreOrphan(nomFichier); erreur != nil || !existe(chemin) {
		t.Fatalf("restauration : %v", erreur)
	}
	_, mis, _, _ := sweepAttachments()
	if mis != 0 || !existe(chemin) {
		t.Fatal("fichier restauré remis à la corbeille")
	}
}

func TestOrphanNameRejectsTraversal(t *testing.T) {
	use(t.TempDir())
	for _, nom := range []string{"../x", ".trash/x", "a/b", ".cache", "", ownersFile} {
		if erreur := trashOrphan(nom); erreur != errOrphanName {
			t.Errorf("%q accepté (%v)", nom, erreur)
		}
	}
}

func TestListOrphansShowsActiveAndTrashed(t *testing.T) {
	use(t.TempDir())
	deposerFichier(t, "a.png", 25*time.Hour)
	deposerFichier(t, "b.png", 25*time.Hour)
	trashOrphan("b.png")
	valeurObtenue := listOrphans()
	if len(valeurObtenue) != 2 {
		t.Fatalf("obtenu %v", valeurObtenue)
	}
	corbeille := 0
	for _, fichier := range valeurObtenue {
		if fichier.Trashed {
			corbeille++
		}
	}
	if corbeille != 1 {
		t.Fatalf("attendu 1 en corbeille, obtenu %d", corbeille)
	}
}

func TestOrphanTrashRefusesSymlinkedTrashDir(t *testing.T) {
	use(t.TempDir())
	deposerFichier(t, nomFichier, 25*time.Hour)
	dehors := t.TempDir()
	os.Symlink(dehors, orphanTrashDir())
	trashOrphan(nomFichier)
	if existe(filepath.Join(dehors, nomFichier)) {
		t.Fatal("fichier déplacé hors du dossier de confiance")
	}
}

func TestSweepKeepsFileYoungerThanAttachGraceEvenWithoutEnvGrace(t *testing.T) {
	use(t.TempDir())
	t.Setenv("GLD_GRACE", "0")
	chemin := deposerFichier(t, nomFichier, 2*time.Hour)
	_, mis, _, _ := sweepAttachments()
	if mis != 0 || !existe(chemin) {
		t.Fatal("brouillon de moins de 24 h mis à la corbeille")
	}
}

func TestAgePurgeKeepsRestoredFile(t *testing.T) {
	use(t.TempDir())
	restaure := deposerFichier(t, nomFichier, 20*24*time.Hour)
	saveOwners(map[string]string{nomFichier: ownerKept})
	deposerFichier(t, "autre.png", 20*24*time.Hour)
	if _, erreur := saveBlob([]byte("x"), ".png", ""); erreur != nil {
		t.Fatal(erreur)
	}
	if !existe(restaure) {
		t.Fatal("fichier restauré effacé par la purge de 14 jours")
	}
	if existe(filepath.Join(imagesDir(), "autre.png")) {
		t.Fatal("fichier ordinaire de plus de 14 jours gardé")
	}
}

func TestTrashOrphanRefusesSessionPrefixedName(t *testing.T) {
	use(t.TempDir())
	nom := sessionA + "-" + nomFichier
	chemin := deposerFichier(t, nom, 25*time.Hour)
	if erreur := trashOrphan(nom); erreur != errOrphanName || !existe(chemin) {
		t.Fatalf("fichier d'une session déplacé (%v)", erreur)
	}
}

func TestTrashOrphanKeepsFileInPlaceWhenStampCannotBeWritten(t *testing.T) {
	use(t.TempDir())
	chemin := deposerFichier(t, nomFichier, 25*time.Hour)
	os.MkdirAll(orphanStampPath(nomFichier), 0o700)
	if erreur := trashOrphan(nomFichier); erreur == nil || !existe(chemin) {
		t.Fatalf("fichier déplacé sans horodatage (%v)", erreur)
	}
}

func TestSweepPrunesIndexEntriesOfMissingFiles(t *testing.T) {
	use(t.TempDir())
	deposerFichier(t, "present.png", time.Minute)
	saveOwners(map[string]string{"present.png": sessionA, "disparu.png": sessionA})
	sweepAttachments()
	valeurObtenue, _ := loadOwners()
	if _, present := valeurObtenue["disparu.png"]; present || valeurObtenue["present.png"] != sessionA {
		t.Fatalf("index après passe : %v", valeurObtenue)
	}
}

func TestAgePurgeSparesEverythingWhenTheIndexIsUnreadable(t *testing.T) {
	use(t.TempDir())
	restaure := deposerFichier(t, nomFichier, 20*24*time.Hour)
	put(t, ownersPath(), "{", 0)
	if _, erreur := saveBlob([]byte("x"), ".png", ""); erreur != nil {
		t.Fatal(erreur)
	}
	if !existe(restaure) {
		t.Fatal("fichier effacé alors que l'index qui le protège est illisible")
	}
}

func TestCitationsFollowASymlinkedProjectsFolder(t *testing.T) {
	cfg, dossierReel := t.TempDir(), t.TempDir()
	use(cfg)
	if err := os.Symlink(dossierReel, root); err != nil {
		t.Skip("liens symboliques indisponibles")
	}
	put(t, filepath.Join(dossierReel, "-p", id1+".jsonl"), `{"m":"@/x/`+imgPrefix+`/`+nomFichier+`"}`+"\n", old)
	valeurObtenue := attachmentCitations()[nomFichier]
	if len(valeurObtenue) != 1 || valeurObtenue[0] != id1 {
		t.Fatalf("valeurObtenue=%v, valeurAttendue=[%s]", valeurObtenue, id1)
	}
}

func TestAgePurgeKeepsFilesOfExistingSessions(t *testing.T) {
	cfg := t.TempDir()
	use(cfg)
	const age = 20 * 24 * time.Hour
	sessionCorbeille, sessionDisparue := "aaaaaaaa-0000-0000-0000-000000000001", "aaaaaaaa-0000-0000-0000-000000000002"
	put(t, filepath.Join(root, "-p", sessionA+".jsonl"), "{}\n", old)
	put(t, filepath.Join(sessionTrashDir(), sessionCorbeille, sessionCorbeille+".jsonl"), "{}\n", old)
	gardes := []string{
		deposerFichier(t, sessionA+"-prefixe.png", age),
		deposerFichier(t, "indexe.png", age),
		deposerFichier(t, sessionCorbeille+"-corbeille.png", age),
	}
	retires := []string{
		deposerFichier(t, sessionDisparue+"-prefixe.png", age),
		deposerFichier(t, "indexe-disparu.png", age),
	}
	saveOwners(map[string]string{"indexe.png": sessionA, "indexe-disparu.png": sessionDisparue})
	if _, erreur := saveBlob([]byte("x"), ".png", ""); erreur != nil {
		t.Fatal(erreur)
	}
	for _, chemin := range gardes {
		if !existe(chemin) {
			t.Errorf("%s effacé alors que sa session existe", filepath.Base(chemin))
		}
	}
	for _, chemin := range retires {
		if existe(chemin) {
			t.Errorf("%s gardé alors que sa session n'existe plus", filepath.Base(chemin))
		}
	}
}

func TestAgePurgeSparesSessionFilesWhenProjectsCannotBeRead(t *testing.T) {
	use(t.TempDir())
	put(t, root, "pas un dossier", 0)
	chemin := deposerFichier(t, sessionA+"-prefixe.png", 20*24*time.Hour)
	if _, erreur := saveBlob([]byte("x"), ".png", ""); erreur != nil {
		t.Fatal(erreur)
	}
	if !existe(chemin) {
		t.Fatal("fichier effacé sans savoir si sa session existe")
	}
}

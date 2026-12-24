package main

// Revue des changements d'une session : ce que git voit de changé dans un dépôt de la session, par rapport à une base.

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const (
	reviewBaseHead     = "head"
	reviewBaseUpstream = "upstream"
	reviewBaseCommit   = "commit"
	reviewCommitsMax   = 30
	reviewUntracked    = "?"
	reviewDiffLinesMax = 2000
	reviewDiffBytesMax = 4 << 20
	gitBinaryMarker    = "Binary files "
)

var (
	errReviewBaseUnavailable = terr("srv.review.baseIndisponible")
	reviewHashRe             = regexp.MustCompile(`^[0-9a-f]{7,64}$`)
)

type ReviewFile struct {
	Path    string `json:"path"`
	Status  string `json:"status"`
	From    string `json:"from,omitempty"` // ancien nom d'un fichier renommé
	Touched bool   `json:"touched"`
}

type ReviewBase struct {
	Kind   string
	Commit string
}

// Un dépôt de session ne nous appartient pas forcément : aucune commande de sa configuration (surveillance de fichiers,
// pilotes de diff, conversions de texte, filtres, vérification de signature) ni aucun transport ne doit s'exécuter pendant
// une simple lecture.
var (
	reviewGitHardening    = []string{"--no-optional-locks", "-c", "core.fsmonitor=false", "-c", "log.showSignature=false"}
	reviewDiffHardening   = []string{"diff", "--no-color", "--no-ext-diff", "--no-textconv", "--ignore-submodules=all", "--submodule=short"}
	reviewGitEnv          = []string{"GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=", "GIT_TERMINAL_PROMPT=0", "GIT_LITERAL_PATHSPECS=1"}
	reviewFilterVariables = []string{"clean", "smudge", "process", "required"}
	gitVersionRe          = regexp.MustCompile(`^git version (\d+)\.(\d+)`)
	errReviewUnsafeRepo   = terr("srv.review.depotNonSur")
)

// reviewGitRun : une commande git de lecture sur un dépôt de session, sortie coupée à reviewDiffBytesMax octets (un fichier
// non suivi peut peser des gigaoctets).
func reviewGitRun(repo string, extraEnv []string, args ...string) (output string, isCapped bool, exitCode int, err error) {
	commandContext, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()
	gitArgs := slices.Concat([]string{"-C", repo}, reviewGitHardening, args)
	cmd := exec.CommandContext(commandContext, "git", gitArgs...) // #nosec G204 G702 -- exécutable fixe, arguments en tableau, sans shell
	cmd.Env = slices.Concat(environNoAuth(), reviewGitEnv, extraEnv)
	applyRunAs(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", false, 0, err
	}
	if err := cmd.Start(); err != nil {
		return "", false, 0, err
	}
	content, _ := io.ReadAll(io.LimitReader(stdout, reviewDiffBytesMax+1))
	if isCapped = len(content) > reviewDiffBytesMax; isCapped {
		content = content[:reviewDiffBytesMax]
		cancel()
	}
	waitErr := cmd.Wait()
	var exitErr *exec.ExitError
	if errors.As(waitErr, &exitErr) {
		exitCode = exitErr.ExitCode()
	}
	if isCapped {
		waitErr = nil
	}
	return strings.TrimRight(string(content), "\n"), isCapped, exitCode, waitErr
}

func reviewGit(repo string, args ...string) (string, error) {
	output, _, _, err := reviewGitRun(repo, nil, args...)
	return output, err
}

// gitVersionAtLeast lit la sortie de `git version`.
func gitVersionAtLeast(versionOutput string, wantMajor, wantMinor int) bool {
	match := gitVersionRe.FindStringSubmatch(versionOutput)
	if match == nil {
		return false
	}
	major, _ := strconv.Atoi(match[1])
	minor, _ := strconv.Atoi(match[2])
	return major > wantMajor || (major == wantMajor && minor >= wantMinor)
}

// gitReadsEnvConfig : GIT_CONFIG_COUNT n'existe que depuis git 2.31 ; un git plus ancien l'ignorerait sans rien dire.
var gitReadsEnvConfig = sync.OnceValue(func() bool {
	versionOutput, _ := gitOut1(".", "version")
	return gitVersionAtLeast(versionOutput, 2, 31)
})

// reviewFilterEnv : de quoi rendre inertes tous les filtres connus de git (il les lance pour comparer un fichier modifié à
// sa version enregistrée). Ceux du compte le sont aussi : un réglage local du dépôt peut leur faire lancer une commande.
// Les clés sont triées ici, par octets, et non par une expression de git ; les neutralisations passent par
// l'environnement, clé et valeur séparées, car un nom de filtre peut contenir « = ». Au moindre doute, aucun diff n'est lancé.
func reviewFilterEnv(repo string) ([]string, error) {
	configKeys, isCapped, _, err := reviewGitRun(repo, nil, "config", "-z", "--name-only", "--list")
	if err != nil || isCapped {
		return nil, errReviewUnsafeRepo
	}
	overrides := map[string]string{}
	for _, configKey := range strings.Split(configKeys, "\x00") {
		lastDot := strings.LastIndexByte(configKey, '.')
		isFilterKey := strings.HasPrefix(configKey, "filter.") && lastDot >= len("filter") && slices.Contains(reviewFilterVariables, configKey[lastDot+1:])
		if !isFilterKey {
			continue
		}
		filterKey := configKey[:lastDot]
		overrides[filterKey+".clean"], overrides[filterKey+".smudge"], overrides[filterKey+".process"] = "", "", ""
		overrides[filterKey+".required"] = "false"
	}
	if len(overrides) == 0 {
		return nil, nil
	}
	if !gitReadsEnvConfig() {
		return nil, errReviewUnsafeRepo
	}
	overrideKeys := slices.Sorted(maps.Keys(overrides))
	environment := []string{"GIT_CONFIG_COUNT=" + strconv.Itoa(len(overrideKeys))}
	for keyIndex, overrideKey := range overrideKeys {
		index := strconv.Itoa(keyIndex)
		environment = append(environment, "GIT_CONFIG_KEY_"+index+"="+overrideKey, "GIT_CONFIG_VALUE_"+index+"="+overrides[overrideKey])
	}
	return environment, nil
}

// reviewDiff : `git diff` durci. Le code de sortie 1 (« il y a des différences ») n'est pas une erreur.
func reviewDiff(repo string, args ...string) (output string, isCapped bool, err error) {
	filterEnv, err := reviewFilterEnv(repo)
	if err != nil {
		return "", false, err
	}
	output, isCapped, exitCode, err := reviewGitRun(repo, filterEnv, append(slices.Clone(reviewDiffHardening), args...)...)
	if exitCode == 1 {
		err = nil
	}
	return output, isCapped, err
}

// reviewCommits : les derniers commits de la branche, parmi lesquels on choisit une base.
func reviewCommits(repo string) []UnpushedCommit {
	logOutput, err := reviewGit(repo, "log", "-n", strconv.Itoa(reviewCommitsMax), "--format=%h"+logFieldSeparator+"%s"+logFieldSeparator+"%cI")
	if err != nil {
		return []UnpushedCommit{}
	}
	return parseUnpushedLog(logOutput)
}

// reviewRef : la référence git à laquelle comparer l'arbre de travail. Un hash n'est accepté que s'il vient de reviewCommits.
func reviewRef(repo string, base ReviewBase) (string, error) {
	switch base.Kind {
	case reviewBaseHead:
		if _, err := reviewGit(repo, "rev-parse", "--verify", "-q", "HEAD"); err != nil {
			// Dépôt sans commit : tout se compare à l'arbre vide.
			return reviewGit(repo, "hash-object", "-t", "tree", "/dev/null")
		}
		return "HEAD", nil
	case reviewBaseUpstream:
		if upstream, _ := reviewGit(repo, "rev-parse", "--abbrev-ref", "@{u}"); upstream == "" {
			return "", errReviewBaseUnavailable
		}
		return "@{u}", nil
	case reviewBaseCommit:
		isProposed := slices.ContainsFunc(reviewCommits(repo), func(commit UnpushedCommit) bool { return commit.Hash == base.Commit })
		if !reviewHashRe.MatchString(base.Commit) || !isProposed {
			return "", errReviewBaseUnavailable
		}
		return base.Commit, nil
	}
	return "", errReviewBaseUnavailable
}

// parseNameStatus lit `git diff --name-status -z` : état puis chemin, séparés par NUL ; un renommage porte deux chemins.
func parseNameStatus(output string) []ReviewFile {
	var files []ReviewFile
	fields := strings.Split(output, "\x00")
	for fieldIndex := 0; fieldIndex+1 < len(fields); fieldIndex += 2 {
		status := fields[fieldIndex]
		if status == "" {
			break
		}
		file := ReviewFile{Status: status[:1], Path: fields[fieldIndex+1]}
		isRename := file.Status == "R" || file.Status == "C"
		if isRename && fieldIndex+2 < len(fields) {
			file.From, file.Path = fields[fieldIndex+1], fields[fieldIndex+2]
			fieldIndex++
		}
		files = append(files, file)
	}
	return files
}

// reviewFiles : les fichiers du dépôt qui diffèrent de la base, non suivis compris, chemins relatifs à repo.
func reviewFiles(repo string, base ReviewBase) (files []ReviewFile, more int, err error) {
	ref, err := reviewRef(repo, base)
	if err != nil {
		return nil, 0, err
	}
	changedOutput, _, err := reviewDiff(repo, "--name-status", "-z", "-M", "--relative", ref, "--")
	if err != nil {
		return nil, 0, err
	}
	files = parseNameStatus(changedOutput)
	untrackedOutput, _ := reviewGit(repo, "ls-files", "--others", "--exclude-standard", "-z")
	for _, untrackedPath := range strings.Split(untrackedOutput, "\x00") {
		if untrackedPath != "" {
			files = append(files, ReviewFile{Path: untrackedPath, Status: reviewUntracked})
		}
	}
	sort.SliceStable(files, func(left, right int) bool { return files[left].Path < files[right].Path })
	if more = len(files) - maxChanges; more > 0 {
		files = files[:maxChanges]
	}
	return files, max(more, 0), nil
}

type ReviewDiff struct {
	Diff      string `json:"diff"`
	Binary    bool   `json:"binary"`
	Truncated bool   `json:"truncated"`
}

// reviewFileDiff : le diff unifié d'un fichier de la liste. Un chemin qui n'en fait pas partie n'atteint jamais git.
func reviewFileDiff(repo string, base ReviewBase, path string) (ReviewDiff, error) {
	files, _, err := reviewFiles(repo, base)
	if err != nil {
		return ReviewDiff{}, err
	}
	fileIndex := slices.IndexFunc(files, func(file ReviewFile) bool { return file.Path == path })
	if fileIndex < 0 {
		return ReviewDiff{}, terr("srv.http_util.requeteInvalide")
	}
	file := files[fileIndex]
	diffArgs := []string{"--no-index", "--", "/dev/null", file.Path}
	if file.Status != reviewUntracked {
		ref, _ := reviewRef(repo, base)
		diffArgs = []string{"-M", "--relative", ref, "--", file.Path}
		if file.From != "" {
			diffArgs = append(diffArgs, file.From)
		}
	}
	diffOutput, isCapped, err := reviewDiff(repo, diffArgs...)
	if err != nil {
		return ReviewDiff{}, err
	}
	diffLines := strings.Split(diffOutput, "\n")
	isBinary := !strings.Contains(diffOutput, "\n@@") && slices.ContainsFunc(diffLines, func(line string) bool { return strings.HasPrefix(line, gitBinaryMarker) })
	if isBinary {
		return ReviewDiff{Binary: true}, nil
	}
	if len(diffLines) > reviewDiffLinesMax {
		diffLines, isCapped = diffLines[:reviewDiffLinesMax], true
	}
	return ReviewDiff{Diff: strings.Join(diffLines, "\n"), Truncated: isCapped}, nil
}

const (
	gitDirName          = ".git"
	gitWorktreesDirName = "worktrees"
)

// resolvedPath : le chemin sans lien symbolique, ou vide s'il ne se résout pas.
func resolvedPath(path string) string {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return ""
	}
	return resolved
}

// gitSingleFiles : ce que git lit à la racine d'un dossier git, en plus des objets et des références.
var gitSingleFiles = []string{"HEAD", "index", "packed-refs", "commondir", "gitdir"}

// hasNoSymlink : aucun lien symbolique sous dir, à aucun niveau. Seule l'absence de dir lui-même est tolérée : toute erreur
// pendant le parcours (entrée retirée en cours de route, dossier illisible) fait refuser.
// ponytail: parcours complet à chaque requête ; garder le résultat par dépôt si un dépôt aux objets non empaquetés le rend lent.
func hasNoSymlink(dir string) bool {
	if _, rootErr := os.Lstat(dir); errors.Is(rootErr, fs.ErrNotExist) { // #nosec G703 -- chemin construit sous un dossier git déjà résolu
		return true
	}
	walkErr := filepath.WalkDir(dir, func(_ string, entry fs.DirEntry, entryErr error) error { // #nosec G703 -- chemin construit sous un dossier git déjà résolu
		if entryErr != nil {
			return entryErr
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return fs.ErrInvalid
		}
		return nil
	})
	return walkErr == nil
}

// isSelfContainedGitDir : git lira les objets, les références et ses fichiers d'état dans ce dossier même, jamais ailleurs
// par un lien symbolique (à quelque niveau que ce soit) ni par objects/info/alternates.
func isSelfContainedGitDir(gitDir string) bool {
	for _, storeName := range []string{"objects", "refs"} {
		if !hasNoSymlink(filepath.Join(gitDir, storeName)) {
			return false
		}
	}
	for _, fileName := range gitSingleFiles {
		fileInfo, err := os.Lstat(filepath.Join(gitDir, fileName)) // #nosec G703 -- chemin construit sous un dossier git déjà résolu
		if err == nil && !fileInfo.Mode().IsRegular() {
			return false
		}
	}
	_, alternatesErr := os.Lstat(filepath.Join(gitDir, "objects", "info", "alternates")) // #nosec G703 -- idem
	return os.IsNotExist(alternatesErr)
}

// isLinkedWorktreeOf : gitDir est une entrée <dépôt principal>/.git/worktrees/<nom>, et le dépôt principal compte bien ce
// dossier de travail parmi les siens (c'est git qui lit ses fichiers de renvoi, pas gld).
func isLinkedWorktreeOf(topLevel, gitDir, commonDir string) bool {
	if filepath.Dir(gitDir) != filepath.Join(commonDir, gitWorktreesDirName) {
		return false
	}
	worktreeList, isCapped, _, err := reviewGitRun(topLevel, nil, "worktree", "list", "--porcelain", "-z")
	if err != nil || isCapped {
		return false
	}
	for _, field := range strings.Split(worktreeList, "\x00") {
		if listedPath, isWorktreeLine := strings.CutPrefix(field, "worktree "); isWorktreeLine && resolvedPath(listedPath) == topLevel {
			return true
		}
	}
	return false
}

// isReviewableRepo : git travaillera dans le dossier vérifié et n'y lira que ses propres objets. Seules deux formes sont
// admises : <dépôt>/.git, ou un worktree lié dont le dépôt principal est lui-même autorisé. core.worktree, un dossier .git
// déporté ou des objets empruntés lui feraient lire un autre endroit, y compris un dossier interdit à l'espace de travail
// (home, config Claude, auth de gld).
func isReviewableRepo(repo string) bool {
	if ideForbiddenRoot(repo) {
		return false
	}
	shownTopLevel, topErr := reviewGit(repo, "rev-parse", "--show-toplevel")
	shownGitDir, gitDirErr := reviewGit(repo, "rev-parse", "--absolute-git-dir")
	shownCommonDir, commonDirErr := reviewGit(repo, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if topErr != nil || gitDirErr != nil || commonDirErr != nil {
		return false
	}
	topLevel, gitDir, commonDir, resolvedRepo := resolvedPath(shownTopLevel), resolvedPath(shownGitDir), resolvedPath(shownCommonDir), resolvedPath(repo)
	if topLevel == "" || gitDir == "" || commonDir == "" || resolvedRepo == "" {
		return false
	}
	if ideForbiddenRoot(topLevel) || !pathUnder(resolvedRepo, topLevel) || !isSelfContainedGitDir(commonDir) || !isSelfContainedGitDir(gitDir) {
		return false
	}
	isPlainRepo := gitDir == filepath.Join(topLevel, gitDirName) && commonDir == gitDir
	mainTopLevel := filepath.Dir(commonDir)
	isAllowedWorktree := filepath.Base(commonDir) == gitDirName && !ideForbiddenRoot(mainTopLevel) && isLinkedWorktreeOf(topLevel, gitDir, commonDir)
	return isPlainRepo || isAllowedWorktree
}

func sessionReviewCandidates(sessionDir string) []string {
	if sessionDir == "" {
		return nil
	}
	return append([]string{sessionDir}, sessionRepos(sessionDir)...)
}

// sessionReviewRepos : les dépôts où la session travaille, son dossier d'abord s'il en est un.
func sessionReviewRepos(sessionDir string) []string {
	repos := []string{}
	for _, repo := range sessionReviewCandidates(sessionDir) {
		if isReviewableRepo(repo) {
			repos = append(repos, repo)
		}
	}
	return repos
}

// requestedReviewRepo : le seul dépôt demandé, s'il est de la session et revu sans risque ; vérifier tous les autres à chaque
// fichier ouvert serait lent. Sans dépôt demandé, tous.
func requestedReviewRepo(sessionDir, requestedRepo string) []string {
	if requestedRepo == "" {
		return sessionReviewRepos(sessionDir)
	}
	if !slices.Contains(sessionReviewCandidates(sessionDir), requestedRepo) || !isReviewableRepo(requestedRepo) {
		return nil
	}
	return []string{requestedRepo}
}

type reviewTarget struct {
	transcriptPath string
	repos          []string
	repo           string
	base           ReviewBase
	hasUpstream    bool
}

// reviewTargetOf lit la session, le dépôt et la base d'une requête. Le dépôt doit être l'un de ceux de la session : aucun
// chemin venu du navigateur n'est interrogé autrement.
func reviewTargetOf(responseWriter http.ResponseWriter, request *http.Request, reposOf func(sessionDir, requestedRepo string) []string) (reviewTarget, bool) {
	refuse := func() (reviewTarget, bool) {
		writeErr(responseWriter, http.StatusBadRequest, "bad_request", L("srv.http_util.requeteInvalide"))
		return reviewTarget{}, false
	}
	sessionID, found := pathID(responseWriter, request, "id")
	if !found {
		return reviewTarget{}, false
	}
	query := request.URL.Query()
	transcriptPath, found := transcript(query.Get("dir"), sessionID)
	if !found {
		return refuse()
	}
	transcriptInfo, err := os.Stat(transcriptPath) // #nosec G703 -- chemin rendu par transcript(), confiné au dossier des sessions
	if err != nil {
		return refuse()
	}
	target := reviewTarget{transcriptPath: transcriptPath, repos: reposOf(info(transcriptPath, transcriptInfo).Cwd, query.Get("repo"))}
	if len(target.repos) == 0 {
		return target, true
	}
	target.repo = query.Get("repo")
	if target.repo == "" {
		target.repo = target.repos[0]
	}
	if !slices.Contains(target.repos, target.repo) {
		return refuse()
	}
	_, upstreamErr := reviewRef(target.repo, ReviewBase{Kind: reviewBaseUpstream})
	target.hasUpstream = upstreamErr == nil
	target.base = ReviewBase{Kind: query.Get("base"), Commit: query.Get("commit")}
	if target.base.Kind == "" {
		target.base.Kind = reviewBaseHead
		if target.hasUpstream {
			target.base.Kind = reviewBaseUpstream
		}
	}
	return target, true
}

func registerReviewRoutes(mux *http.ServeMux) {
	registerReviewCommentRoutes(mux)
	everyRepo := func(sessionDir, _ string) []string { return sessionReviewRepos(sessionDir) }
	mux.HandleFunc("GET /v1/sessions/{id}/review", func(responseWriter http.ResponseWriter, request *http.Request) {
		target, isValid := reviewTargetOf(responseWriter, request, everyRepo)
		if !isValid {
			return
		}
		files, more := []ReviewFile{}, 0
		commits := []UnpushedCommit{}
		if target.repo != "" {
			var err error
			if files, more, err = reviewFiles(target.repo, target.base); err != nil {
				writeErr(responseWriter, http.StatusBadRequest, "bad_request", err.Error())
				return
			}
			markTouched(files, target.repo, sessionTouchedPaths(target.transcriptPath))
			commits = reviewCommits(target.repo)
		}
		writeJSON(responseWriter, http.StatusOK, map[string]any{
			"repos": target.repos, "repo": target.repo, "base": target.base.Kind, "commit": target.base.Commit,
			"bases": map[string]bool{reviewBaseUpstream: target.hasUpstream}, "commits": commits, "files": files, "more": more,
		})
	})
	mux.HandleFunc("GET /v1/sessions/{id}/review/diff", func(responseWriter http.ResponseWriter, request *http.Request) {
		target, isValid := reviewTargetOf(responseWriter, request, requestedReviewRepo)
		if !isValid {
			return
		}
		if target.repo == "" {
			writeErr(responseWriter, http.StatusBadRequest, "bad_request", L("srv.http_util.requeteInvalide"))
			return
		}
		fileDiff, err := reviewFileDiff(target.repo, target.base, request.URL.Query().Get("path"))
		if err != nil {
			writeErr(responseWriter, http.StatusBadRequest, "bad_request", err.Error())
			return
		}
		writeJSON(responseWriter, http.StatusOK, fileDiff)
	})
}

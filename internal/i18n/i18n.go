// Copyright 2026 Jose Ramos
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package i18n holds the user-facing strings in English and Spanish.
// Package i18n contiene los textos de la interfaz en ingles y espanol.
package i18n

import (
	"errors"
	"fmt"
)

// Lang is a supported UI language.
type Lang string

const (
	EN Lang = "en"
	ES Lang = "es"
)

var current = EN

// Set changes the active language; unknown values fall back to English.
func Set(l string) {
	if Lang(l) == ES {
		current = ES
		return
	}
	current = EN
}

// Current returns the active language.
func Current() Lang { return current }

// T returns the translation of key, formatted with args.
func T(key string, args ...any) string {
	entry, ok := messages[key]
	if !ok {
		return key
	}
	s := entry[current]
	if s == "" {
		s = entry[EN]
	}
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}

// Errorf returns a translated error; the message may wrap others with %w.
func Errorf(key string, args ...any) error {
	entry, ok := messages[key]
	if !ok {
		return errors.New(key)
	}
	s := entry[current]
	if s == "" {
		s = entry[EN]
	}
	return fmt.Errorf(s, args...)
}

var messages = map[string]map[Lang]string{
	"mirror.repaired":          {EN: "Hooks of mirror %q installed (post-commit and pre-push).", ES: "Hooks del espejo %q instalados (post-commit y pre-push)."},
	"app.tagline":              {EN: "Manage your Git profiles and mirror repositories between accounts, with the right identity and GPG signature on every commit.", ES: "Gestiona tus perfiles de Git y espeja repositorios entre cuentas, con la identidad y la firma GPG correctas en cada commit."},
	"menu.mirrors":             {EN: "Mirrors", ES: "Espejos"},
	"help.profiles":            {EN: "a add · e edit · d delete · u restore deleted · m mirror · v show GPG · esc back", ES: "a agregar · e editar · d eliminar · u restaurar eliminados · m espejo · v ver GPG · esc volver"},
	"help.mirrors":             {EN: "a add · s sync now · S sync all · t tags on/off · r remove · u restore removed · h repair hooks · p prune · esc back", ES: "a agregar · s sincronizar · S sincronizar todo · t tags sí/no · r quitar · u restaurar quitados · h reparar hooks · p limpiar obsoletos · esc volver"},
	"form.help":                {EN: "tab/↑↓ move · ←/→ change option · ctrl+r show GPG · enter next · ctrl+s save · esc cancel", ES: "tab/↑↓ mover · ←/→ cambiar opción · ctrl+r ver GPG · enter siguiente · ctrl+s guardar · esc cancelar"},
	"form.addProfile":          {EN: "New profile (Single Mode)", ES: "Nuevo perfil (Single Mode)"},
	"form.editProfile":         {EN: "Edit profile %q", ES: "Editar perfil %q"},
	"form.addMirror":           {EN: "New mirror (Mirror Mode)", ES: "Nuevo espejo (Mirror Mode)"},
	"form.globalDefault":       {EN: "global default", ES: "predeterminado global"},
	"field.label":              {EN: "Label", ES: "Etiqueta"},
	"field.provider":           {EN: "Provider", ES: "Proveedor"},
	"field.name":               {EN: "Name", ES: "Nombre"},
	"field.email":              {EN: "Email", ES: "Correo"},
	"field.gpg":                {EN: "GPG key ID (optional)", ES: "ID de clave GPG (opcional)"},
	"field.dir":                {EN: "Projects folder", ES: "Carpeta de proyectos"},
	"field.gitconfig":          {EN: "Profile gitconfig", ES: "Gitconfig del perfil"},
	"field.default":            {EN: "Global ~/.gitconfig identity", ES: "Identidad global ~/.gitconfig"},
	"field.id":                 {EN: "Mirror ID", ES: "ID del espejo"},
	"field.sourceProfile":      {EN: "Source profile", ES: "Perfil origen"},
	"field.sourceRepo":         {EN: "Source repo", ES: "Repo origen"},
	"field.targetProfile":      {EN: "Target profile", ES: "Perfil destino"},
	"field.targetRepo":         {EN: "Target repo", ES: "Repo destino"},
	"field.subdir":             {EN: "Subfolder in target", ES: "Subcarpeta en destino"},
	"field.commitMode":         {EN: "Commit mode", ES: "Modo de commit"},
	"field.syncMode":           {EN: "Sync mode", ES: "Modo de sync"},
	"field.exclude":            {EN: "Extra exclusions", ES: "Exclusiones extra"},
	"field.push":               {EN: "Push after sync", ES: "Push tras sincronizar"},
	"yes":                      {EN: "yes", ES: "sí"},
	"no":                       {EN: "no", ES: "no"},
	"profile.updated":          {EN: "Profile %q updated.", ES: "Perfil %q actualizado."},
	"profile.askDeleteDefault": {EN: "Remove default profile %q from GitReflekt? Your ~/.gitconfig is NOT modified or renamed, because other profiles depend on it.", ES: "¿Quitar el perfil predeterminado %q de GitReflekt? Tu ~/.gitconfig NO se modifica ni se renombra, porque otros perfiles dependen de él."},
	"profile.unregistered":     {EN: "Profile %q removed from GitReflekt. ~/.gitconfig was not touched.", ES: "Perfil %q quitado de GitReflekt. ~/.gitconfig no se tocó."},
	"profile.askDelete":        {EN: "Delete profile %q? Its gitconfig will be renamed with -deleted and its includeIf removed.", ES: "¿Eliminar el perfil %q? Su gitconfig se renombrará con -deleted y se quitará su includeIf."},
	"profiles.emptyTUI":        {EN: "No profiles yet. Press a to add one.", ES: "Aún no hay perfiles. Pulsa a para agregar uno."},
	"mirrors.title":            {EN: "Mirrors", ES: "Espejos"},
	"mirrors.empty":            {EN: "No mirrors yet. Press a to add one.", ES: "Aún no hay espejos. Pulsa a para agregar uno."},
	"mirror.needProfiles":      {EN: "A mirror needs at least two profiles.", ES: "Un espejo necesita al menos dos perfiles."},
	"mirror.reposRequired":     {EN: "Source and target repos are required.", ES: "Los repos origen y destino son obligatorios."},
	"mirror.sameProfile":       {EN: "Source and target profiles must differ.", ES: "Los perfiles origen y destino deben ser distintos."},
	"mirror.askRemove":         {EN: "Stop mirroring %q? Synchronization between platforms will stop; its hook line is disabled and nothing is deleted.", ES: "¿Dejar de sincronizar %q? Ya no habrá sincronización entre plataformas; se desactiva su línea del hook y no se borra nada."},
	"sync.running":             {EN: "GitReflekt: syncing %q...", ES: "GitReflekt: sincronizando %q..."},
	"sync.busy":                {EN: "Syncing...", ES: "Sincronizando..."},
	"menu.profiles":            {EN: "Manage profiles", ES: "Gestionar perfiles"},
	"menu.preferences":         {EN: "Preferences", ES: "Preferencias"},
	"menu.exit":                {EN: "Exit", ES: "Salir"},
	"status.summary":           {EN: "%d profiles · %d mirrors", ES: "%d perfiles · %d espejos"},
	"help.nav":                 {EN: "↑/↓ move · enter select · esc back · q quit", ES: "↑/↓ mover · enter elegir · esc volver · q salir"},
	"profiles.title":           {EN: "Profiles", ES: "Perfiles"},
	"profiles.empty":           {EN: "No profiles yet. Add one with `gitreflekt profile add`.", ES: "Aún no hay perfiles. Agrega uno con `gitreflekt profile add`."},
	"profiles.mirror":          {EN: "mirror", ES: "espejo"},
	"profiles.single":          {EN: "single", ES: "individual"},
	"profiles.default":         {EN: "default", ES: "predeterminado"},
	"prefs.title":              {EN: "Preferences", ES: "Preferencias"},
	"prefs.language":           {EN: "Language: %s", ES: "Idioma: %s"},
	"prefs.syncmode":           {EN: "Default sync mode: %s", ES: "Modo de sync por defecto: %s"},
	"prefs.gpgagent":           {EN: "Configure gpg-agent cache (8 h / 12 h)", ES: "Configurar caché de gpg-agent (8 h / 12 h)"},
	"prefs.saved":              {EN: "Saved.", ES: "Guardado."},
	"gpg.updated":              {EN: "Updated %s. Run `gpgconf --reload gpg-agent` to apply.", ES: "Se actualizó %s. Ejecuta `gpgconf --reload gpg-agent` para aplicarlo."},
	"gpg.unchanged":            {EN: "%s already has the recommended cache times.", ES: "%s ya tiene los tiempos de caché recomendados."},
	"profile.created":          {EN: "Profile %q created. Projects folder: %s", ES: "Perfil %q creado. Carpeta de proyectos: %s"},
	"profile.deleted":          {EN: "Profile %q deleted. Renamed: %s", ES: "Perfil %q eliminado. Renombrado: %s"},
	"profile.warnMirror": {
		EN: "Profile %q is part of %d mirror(s). Deleting it stops synchronization between platforms. Its files will be renamed, not deleted.",
		ES: "El perfil %q forma parte de %d espejo(s). Al eliminarlo ya no habrá sincronización entre plataformas. Sus archivos se renombrarán, no se borrarán.",
	},
	"confirm":        {EN: "Continue? [y/N] ", ES: "¿Continuar? [s/N] "},
	"aborted":        {EN: "Aborted.", ES: "Cancelado."},
	"mirror.added":   {EN: "Mirror %q added; post-commit and pre-push hooks installed in %s", ES: "Espejo %q agregado; hooks post-commit y pre-push instalados en %s"},
	"mirror.removed": {EN: "Mirror %q removed; its hook line was disabled.", ES: "Espejo %q eliminado; se desactivó su línea del hook."},
	"mirror.sameIdentity": {
		EN: "Both profiles share name and email. Consider Git multi-remote push instead:\n  git remote set-url --add --push origin <url>",
		ES: "Ambos perfiles comparten nombre y correo. Considera usar multi-remote de Git:\n  git remote set-url --add --push origin <url>",
	},
	"prune.none":     {EN: "No stale mirrors.", ES: "No hay espejos obsoletos."},
	"prune.stale":    {EN: "Mirror %q points to a missing folder:\n  source: %s\n  target: %s", ES: "El espejo %q apunta a una carpeta inexistente:\n  origen: %s\n  destino: %s"},
	"prune.remove":   {EN: "Remove it from mirrors.json? [y/N] ", ES: "¿Quitarlo de mirrors.json? [s/N] "},
	"sync.ask":       {EN: "GitReflekt: sync mirror %q now? [y/N] ", ES: "GitReflekt: ¿sincronizar el espejo %q ahora? [s/N] "},
	"sync.skipped":   {EN: "Mirror %q skipped: %s", ES: "Espejo %q omitido: %s"},
	"sync.done":      {EN: "Mirror %q: %d copied, %d deleted, %d unchanged%s", ES: "Espejo %q: %d copiados, %d borrados, %d sin cambios%s"},
	"sync.committed": {EN: ", %d commit(s) created", ES: ", %d commit(s) creado(s)"},
	"sync.pushed":    {EN: ", pushed", ES: ", push realizado"},

	"help.trash":             {EN: "enter restore · esc back", ES: "enter restaurar · esc volver"},
	"profiles.trashTitle":    {EN: "Deleted profiles", ES: "Perfiles eliminados"},
	"mirrors.trashTitle":     {EN: "Removed mirrors", ES: "Espejos quitados"},
	"trash.empty":            {EN: "Nothing to restore.", ES: "No hay nada que restaurar."},
	"profile.restored":       {EN: "Profile %q restored. Projects folder: %s", ES: "Perfil %q restaurado. Carpeta de proyectos: %s"},
	"profile.restoreMirrors": {EN: "Its mirrors stay disabled until you restore them: %s", ES: "Sus espejos siguen desactivados hasta que los restaures: %s"},
	"mirror.restored":        {EN: "Mirror %q restored and its hooks reinstalled. The next sync replays the commits made meanwhile.", ES: "Espejo %q restaurado y sus hooks reinstalados. La próxima sincronización replicará los commits hechos mientras tanto."},
	"prune.askTUI":           {EN: "Mirror %q points to a missing folder:\n  source: %s\n  target: %s\nRemove it from mirrors.json? It cannot be restored afterwards.", ES: "El espejo %q apunta a una carpeta inexistente:\n  origen: %s\n  destino: %s\n¿Quitarlo de mirrors.json? Después no se podrá restaurar."},
	"prune.done":             {EN: "Stale mirrors removed: %d.", ES: "Espejos obsoletos quitados: %d."},
	"sync.upToDate":          {EN: "already up to date", ES: "ya está al día"},
	"sync.onlyOwn":           {EN: "only GitReflekt commits are pending", ES: "solo hay commits de GitReflekt pendientes"},
	"sync.otherBranch":       {EN: "source is on %q, only %q is mirrored", ES: "el origen está en %q y solo se replica %q"},
	"sync.askDelete": {
		EN: "The first sync of %q deletes %d file(s) from the target that are not in the source:\n%s\nThey stay in the Git history of the target.",
		ES: "La primera sincronización de %q borra %d archivo(s) del destino que no están en el origen:\n%s\nSeguirán en el historial de Git del destino.",
	},
	"sync.more":        {EN: "... and %d more", ES: "... y %d más"},
	"flag.allowDelete": {EN: "let the first sync delete target files without asking", ES: "permitir que la primera sincronización borre archivos del destino sin preguntar"},
	"err.deletion":     {EN: "the first sync would delete %d file(s) from the target; run `gitreflekt sync --repo %s` to review them", ES: "la primera sincronización borraría %d archivo(s) del destino; ejecuta `gitreflekt sync --repo %s` para revisarlos"},
	"err.targetDirty":  {EN: "the target has uncommitted changes, commit or stash them first: %s", ES: "el destino tiene cambios sin commit; haz commit o stash antes: %s"},
	"err.exposed":      {EN: "target: %q was ignored by Git and would now be committed; move it away or ignore it in the target's root .gitignore", ES: "destino: Git ignoraba %q y ahora se incluiría en el commit; muévelo o ignóralo en el .gitignore raíz del destino"},
	"err.undo":         {EN: "the target could not be put back as it was: %w", ES: "no se pudo dejar el destino como estaba: %w"},
	"sync.tags":        {EN: ", %d tag(s) replicated", ES: ", %d tag(s) replicado(s)"},
	"sync.tagsPushed":  {EN: ", tags pushed", ES: ", push de tags realizado"},
	"sync.tagsSkipped": {EN: "; tags not replicated (no equivalent commit, or name already used): %s", ES: "; tags no replicados (sin commit equivalente o nombre ya usado): %s"},
	"mirror.tagsOn":    {EN: "Mirror %q now replicates tags, starting with the next sync.", ES: "El espejo %q replicará los tags desde la próxima sincronización."},
	"mirror.tagsOff":   {EN: "Mirror %q no longer replicates tags; existing ones stay.", ES: "El espejo %q ya no replica tags; los existentes se conservan."},
	"field.tags":       {EN: "Replicate tags", ES: "Replicar tags"},
	"flag.tags":        {EN: "replicate source tags too", ES: "replicar también los tags del origen"},
	"flag.version":     {EN: "show the version", ES: "mostrar la versión"},
	"cli.mirrors.tags": {EN: "Turn tag replication on or off for a mirror", ES: "Activar o desactivar la réplica de tags de un espejo"},
	"err.onOff":        {EN: "expected on or off, got %q", ES: "se esperaba on u off, no %q"},
	"build.building":   {EN: "building %s", ES: "compilando %s"},

	"err.source":             {EN: "source: %w", ES: "origen: %w"},
	"err.target":             {EN: "target: %w", ES: "destino: %w"},
	"err.mirror":             {EN: "mirror %s: %w", ES: "espejo %s: %w"},
	"err.hook":               {EN: "%s hook: %w", ES: "hook %s: %w"},
	"err.targetBranch":       {EN: "target is on %q, switch it to %q first", ES: "el destino está en %q; cámbialo antes a %q"},
	"err.subdirAbs":          {EN: "target subdir must be relative to the target repo", ES: "la subcarpeta debe ser relativa al repo destino"},
	"err.subdirOutside":      {EN: "target subdir %q is outside the target repo", ES: "la subcarpeta %q está fuera del repo destino"},
	"err.invalidLabel":       {EN: "invalid label %q: use letters, digits, '.', '_' or '-'", ES: "etiqueta no válida %q: usa letras, dígitos, '.', '_' o '-'"},
	"err.invalidMirrorID":    {EN: "invalid mirror id %q: use letters, digits, '.', '_' or '-'", ES: "ID de espejo no válido %q: usa letras, dígitos, '.', '_' o '-'"},
	"err.invalidEmail":       {EN: "invalid email %q", ES: "correo no válido %q"},
	"err.identityRequired":   {EN: "name and email are required", ES: "el nombre y el correo son obligatorios"},
	"err.dirRequired":        {EN: "projects folder is required", ES: "la carpeta de proyectos es obligatoria"},
	"err.profileExists":      {EN: "profile %q already exists", ES: "el perfil %q ya existe"},
	"err.profileNotFound":    {EN: "profile %q not found", ES: "no se encontró el perfil %q"},
	"err.profileNotDeleted":  {EN: "no deleted profile %q to restore", ES: "no hay ningún perfil eliminado %q que restaurar"},
	"err.defaultExists":      {EN: "profile %q is already the default", ES: "el perfil %q ya es el predeterminado"},
	"err.folderInUse":        {EN: "%s already uses another gitconfig: %s", ES: "%s ya usa otro gitconfig: %s"},
	"err.configExists":       {EN: "%s already exists and will not be overwritten", ES: "%s ya existe y no se sobrescribirá"},
	"err.mirrorExists":       {EN: "mirror %q already exists", ES: "el espejo %q ya existe"},
	"err.mirrorNotFound":     {EN: "mirror %q not found", ES: "no se encontró el espejo %q"},
	"err.mirrorNotDeleted":   {EN: "no removed mirror %q to restore", ES: "no hay ningún espejo quitado %q que restaurar"},
	"err.mirrorNeedsProfile": {EN: "profile %q is not active, restore it first", ES: "el perfil %q no está activo; restáuralo primero"},
	"err.commitMode":         {EN: "unknown commit mode %q: use per-commit or grouped", ES: "modo de commit desconocido %q: usa per-commit o grouped"},
	"err.syncMode":           {EN: "unknown sync mode %q: use auto, ask or manual", ES: "modo de sync desconocido %q: usa auto, ask o manual"},
	"err.sameFolder":         {EN: "source and target must be different folders", ES: "el origen y el destino deben ser carpetas distintas"},
	"err.settingsLine":       {EN: "%s:%d: expected key = value", ES: "%s:%d: se esperaba clave = valor"},
	"err.settingsQuoted":     {EN: "%s:%d: value must be a quoted string", ES: "%s:%d: el valor debe ir entre comillas"},
	"err.settingsSyncMode":   {EN: "%s: unknown sync_mode %q", ES: "%s: sync_mode desconocido %q"},
	"err.buildOption":        {EN: "unknown --option %q: use all, windows, macos or linux", ES: "--option desconocida %q: usa all, windows, macos o linux"},
	"err.syncTarget":         {EN: "use --repo <id> or --all", ES: "usa --repo <id> o --all"},
	"err.unknownCommand":     {EN: "unknown command %q for %q", ES: "comando desconocido %q para %q"},
	"err.didYouMean":         {EN: "\n\nDid you mean this?\n\t%s", ES: "\n\n¿Quisiste decir esto?\n\t%s"},
	"err.unexpectedArg":      {EN: "unexpected argument %q for %q", ES: "argumento inesperado %q para %q"},
	"err.argCount":           {EN: "%q needs %d argument(s), received %d", ES: "%q necesita %d argumento(s), se recibieron %d"},
	"err.flagsRequired":      {EN: "required flag(s) not set: %s", ES: "faltan opciones obligatorias: %s"},
	"err.unknownFlag":        {EN: "unknown flag: %s", ES: "opción desconocida: %s"},
	"err.unknownShorthand":   {EN: "unknown shorthand flag: %s", ES: "opción corta desconocida: %s"},
	"err.flagNeedsArg":       {EN: "flag needs an argument: %s", ES: "la opción necesita un valor: %s"},
	"err.flagValue":          {EN: "invalid value %s for flag %s", ES: "valor no válido %s para la opción %s"},

	"cli.usage":           {EN: "Usage:", ES: "Uso:"},
	"cli.aliases":         {EN: "Aliases:", ES: "Alias:"},
	"cli.commands":        {EN: "Available Commands:", ES: "Comandos disponibles:"},
	"cli.flags":           {EN: "Flags:", ES: "Opciones:"},
	"cli.globalFlags":     {EN: "Global Flags:", ES: "Opciones globales:"},
	"cli.command":         {EN: "[command]", ES: "[comando]"},
	"cli.options":         {EN: "[flags]", ES: "[opciones]"},
	"cli.default":         {EN: "(default ", ES: "(por defecto "},
	"cli.more":            {EN: "Use \"{{.CommandPath}} [command] --help\" for more information about a command.", ES: "Usa \"{{.CommandPath}} [comando] --help\" para ver más información de un comando."},
	"cli.help":            {EN: "Help about any command", ES: "Ayuda sobre cualquier comando"},
	"cli.completion":      {EN: "Generate the shell autocompletion script", ES: "Generar el script de autocompletado de la terminal"},
	"cli.completionShell": {EN: "Generate the autocompletion script for %s", ES: "Generar el script de autocompletado para %s"},
	"cli.root":            {EN: "Manage multiple Git profiles and mirror repositories between accounts", ES: "Gestiona varios perfiles de Git y replica repositorios entre cuentas"},
	"cli.build":           {EN: "Build GitReflekt binaries (run from the source tree)", ES: "Compilar los binarios de GitReflekt (desde el código fuente)"},
	"cli.gpgAgent":        {EN: "Set gpg-agent cache times so the passphrase is asked less often", ES: "Ajustar la caché de gpg-agent para que pida menos la contraseña"},
	"cli.sync":            {EN: "Sync a mirror (also called by the hooks)", ES: "Sincronizar un espejo (también lo llaman los hooks)"},
	"cli.profile":         {EN: "Add, list, delete or restore Git profiles", ES: "Agregar, listar, eliminar o restaurar perfiles de Git"},
	"cli.profile.add":     {EN: "Create a profile: projects folder, profile gitconfig and includeIf", ES: "Crear un perfil: carpeta de proyectos, gitconfig e includeIf"},
	"cli.profile.list":    {EN: "List profiles", ES: "Listar perfiles"},
	"cli.profile.delete":  {EN: "Delete a profile (its files are renamed with -deleted, never removed)", ES: "Eliminar un perfil (sus archivos se renombran con -deleted, nunca se borran)"},
	"cli.profile.restore": {EN: "Restore a deleted profile", ES: "Restaurar un perfil eliminado"},
	"cli.mirrors":         {EN: "Add, list, remove, restore, prune or repair mirrors", ES: "Agregar, listar, quitar, restaurar, limpiar o reparar espejos"},
	"cli.mirrors.add":     {EN: "Link a source repo to a target repo and install the hooks", ES: "Vincular un repo origen con uno destino e instalar los hooks"},
	"cli.mirrors.list":    {EN: "List mirrors", ES: "Listar espejos"},
	"cli.mirrors.remove":  {EN: "Stop mirroring: disable the hooks and mark the entry as removed", ES: "Dejar de replicar: desactivar los hooks y marcar la entrada como quitada"},
	"cli.mirrors.restore": {EN: "Restore a removed mirror and reinstall its hooks", ES: "Restaurar un espejo quitado y reinstalar sus hooks"},
	"cli.mirrors.prune":   {EN: "Find mirrors pointing to missing folders and ask before removing them", ES: "Buscar espejos con carpetas inexistentes y preguntar antes de quitarlos"},
	"cli.mirrors.repair":  {EN: "Reinstall the post-commit and pre-push hooks of every mirror", ES: "Reinstalar los hooks post-commit y pre-push de todos los espejos"},
	"flag.help":           {EN: "help for %s", ES: "ayuda de %s"},
	"flag.lang":           {EN: "UI language: en or es (overrides config.toml)", ES: "idioma: en o es (tiene prioridad sobre config.toml)"},
	"flag.option":         {EN: "all, windows, macos or linux", ES: "all, windows, macos o linux"},
	"flag.out":            {EN: "output folder for the binaries", ES: "carpeta de salida de los binarios"},
	"flag.name":           {EN: "user.name (required)", ES: "user.name (obligatorio)"},
	"flag.email":          {EN: "user.email (required)", ES: "user.email (obligatorio)"},
	"flag.provider":       {EN: "GitHub, GitLab, Bitbucket, ...", ES: "GitHub, GitLab, Bitbucket, ..."},
	"flag.signingKey":     {EN: "GPG key ID (only the ID)", ES: "ID de la clave GPG (solo el ID)"},
	"flag.dir":            {EN: "projects folder (default <projects_root>/<label>)", ES: "carpeta de proyectos (por defecto <projects_root>/<label>)"},
	"flag.gitconfig":      {EN: "profile gitconfig; an existing file is adopted as is", ES: "gitconfig del perfil; si ya existe se usa sin cambios"},
	"flag.default":        {EN: "register the identity of the global ~/.gitconfig", ES: "registrar la identidad global de ~/.gitconfig"},
	"flag.deleted":        {EN: "list deleted entries that can be restored", ES: "listar las entradas eliminadas que se pueden restaurar"},
	"flag.yes":            {EN: "skip the mirror warning", ES: "omitir el aviso de espejos"},
	"flag.sourceProfile":  {EN: "source profile label (required)", ES: "etiqueta del perfil origen (obligatorio)"},
	"flag.source":         {EN: "source repo folder (required)", ES: "carpeta del repo origen (obligatorio)"},
	"flag.targetProfile":  {EN: "target profile label (required)", ES: "etiqueta del perfil destino (obligatorio)"},
	"flag.target":         {EN: "target repo folder (required)", ES: "carpeta del repo destino (obligatorio)"},
	"flag.subdir":         {EN: "folder inside the target repo", ES: "carpeta dentro del repo destino"},
	"flag.commitMode":     {EN: "per-commit or grouped", ES: "per-commit o grouped"},
	"flag.syncMode":       {EN: "auto, ask or manual (default: global preference)", ES: "auto, ask o manual (por defecto: preferencia global)"},
	"flag.exclude":        {EN: "extra exclusion patterns", ES: "patrones de exclusión adicionales"},
	"flag.push":           {EN: "push the target after each sync", ES: "hacer push del destino tras cada sincronización"},
	"flag.repo":           {EN: "mirror id from mirrors.json", ES: "ID del espejo en mirrors.json"},
	"flag.all":            {EN: "sync every mirror", ES: "sincronizar todos los espejos"},
	"flag.hook":           {EN: "invoked from a Git hook (honors the sync mode)", ES: "llamado desde un hook de Git (respeta el modo de sync)"},
	"flag.noPush":         {EN: "commit in the target but do not push", ES: "crear los commits en el destino sin hacer push"},
}

// Yes reports whether answer is an affirmative reply in either language.
func Yes(answer string) bool {
	switch answer {
	case "y", "Y", "yes", "s", "S", "si", "sí":
		return true
	}
	return false
}

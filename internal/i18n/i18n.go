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

import "fmt"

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

var messages = map[string]map[Lang]string{
	"mirror.repaired":          {EN: "Hooks of mirror %q installed (post-commit and pre-push).", ES: "Hooks del espejo %q instalados (post-commit y pre-push)."},
	"app.tagline":              {EN: "Manage your Git profiles and mirror repositories between accounts, with the right identity and GPG signature on every commit.", ES: "Gestiona tus perfiles de Git y espeja repositorios entre cuentas, con la identidad y la firma GPG correctas en cada commit."},
	"menu.mirrors":             {EN: "Mirrors", ES: "Espejos"},
	"help.profiles":            {EN: "a add · e edit · d delete · m mirror · v show GPG · esc back", ES: "a agregar · e editar · d eliminar · m espejo · v ver GPG · esc volver"},
	"help.mirrors":             {EN: "a add · s sync now · r remove · esc back", ES: "a agregar · s sincronizar · r quitar · esc volver"},
	"form.help":                {EN: "tab/↑↓ move · ←/→ change option · ctrl+r show GPG · enter next · ctrl+s save · esc cancel", ES: "tab/↑↓ mover · ←/→ cambiar opcion · ctrl+r ver GPG · enter siguiente · ctrl+s guardar · esc cancelar"},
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
	"profile.askDeleteDefault": {EN: "Remove default profile %q from GitReflekt? Your ~/.gitconfig is NOT modified or renamed, because other profiles depend on it.", ES: "¿Quitar el perfil predeterminado %q de GitReflekt? Tu ~/.gitconfig NO se modifica ni se renombra, porque otros perfiles dependen de el."},
	"profile.unregistered":     {EN: "Profile %q removed from GitReflekt. ~/.gitconfig was not touched.", ES: "Perfil %q quitado de GitReflekt. ~/.gitconfig no se toco."},
	"profile.askDelete":        {EN: "Delete profile %q? Its gitconfig will be renamed with -deleted and its includeIf removed.", ES: "¿Eliminar el perfil %q? Su gitconfig se renombrara con -deleted y se quitara su includeIf."},
	"profiles.emptyTUI":        {EN: "No profiles yet. Press a to add one.", ES: "Aun no hay perfiles. Pulsa a para agregar uno."},
	"mirrors.title":            {EN: "Mirrors", ES: "Espejos"},
	"mirrors.empty":            {EN: "No mirrors yet. Press a to add one.", ES: "Aun no hay espejos. Pulsa a para agregar uno."},
	"mirror.needProfiles":      {EN: "A mirror needs at least two profiles.", ES: "Un espejo necesita al menos dos perfiles."},
	"mirror.reposRequired":     {EN: "Source and target repos are required.", ES: "Los repos origen y destino son obligatorios."},
	"mirror.sameProfile":       {EN: "Source and target profiles must differ.", ES: "Los perfiles origen y destino deben ser distintos."},
	"mirror.askRemove":         {EN: "Stop mirroring %q? Synchronization between platforms will stop; its hook line is disabled and nothing is deleted.", ES: "¿Dejar de sincronizar %q? Ya no habra sincronizacion entre plataformas; se desactiva su linea del hook y no se borra nada."},
	"sync.running":             {EN: "GitReflekt: syncing %q...", ES: "GitReflekt: sincronizando %q..."},
	"sync.busy":                {EN: "Syncing...", ES: "Sincronizando..."},
	"menu.profiles":            {EN: "Manage profiles", ES: "Gestionar perfiles"},
	"menu.preferences":         {EN: "Preferences", ES: "Preferencias"},
	"menu.exit":                {EN: "Exit", ES: "Salir"},
	"status.summary":           {EN: "%d profiles · %d mirrors", ES: "%d perfiles · %d espejos"},
	"help.nav":                 {EN: "↑/↓ move · enter select · esc back · q quit", ES: "↑/↓ mover · enter elegir · esc volver · q salir"},
	"profiles.title":           {EN: "Profiles", ES: "Perfiles"},
	"profiles.empty":           {EN: "No profiles yet. Add one with `gitreflekt profile add`.", ES: "Aun no hay perfiles. Agrega uno con `gitreflekt profile add`."},
	"profiles.mirror":          {EN: "mirror", ES: "espejo"},
	"profiles.single":          {EN: "single", ES: "individual"},
	"profiles.default":         {EN: "default", ES: "predeterminado"},
	"prefs.title":              {EN: "Preferences", ES: "Preferencias"},
	"prefs.language":           {EN: "Language: %s", ES: "Idioma: %s"},
	"prefs.syncmode":           {EN: "Default sync mode: %s", ES: "Modo de sync por defecto: %s"},
	"prefs.gpgagent":           {EN: "Configure gpg-agent cache (8 h / 12 h)", ES: "Configurar cache de gpg-agent (8 h / 12 h)"},
	"prefs.saved":              {EN: "Saved.", ES: "Guardado."},
	"gpg.updated":              {EN: "Updated %s. Run `gpgconf --reload gpg-agent` to apply.", ES: "Se actualizo %s. Ejecuta `gpgconf --reload gpg-agent` para aplicarlo."},
	"gpg.unchanged":            {EN: "%s already has the recommended cache times.", ES: "%s ya tiene los tiempos de cache recomendados."},
	"profile.created":          {EN: "Profile %q created. Projects folder: %s", ES: "Perfil %q creado. Carpeta de proyectos: %s"},
	"profile.deleted":          {EN: "Profile %q deleted. Renamed: %s", ES: "Perfil %q eliminado. Renombrado: %s"},
	"profile.warnMirror": {
		EN: "Profile %q is part of %d mirror(s). Deleting it stops synchronization between platforms. Its files will be renamed, not deleted.",
		ES: "El perfil %q forma parte de %d espejo(s). Al eliminarlo ya no habra sincronizacion entre plataformas. Sus archivos se renombraran, no se borraran.",
	},
	"confirm":        {EN: "Continue? [y/N] ", ES: "¿Continuar? [s/N] "},
	"aborted":        {EN: "Aborted.", ES: "Cancelado."},
	"mirror.added":   {EN: "Mirror %q added; post-commit and pre-push hooks installed in %s", ES: "Espejo %q agregado; hooks post-commit y pre-push instalados en %s"},
	"mirror.removed": {EN: "Mirror %q removed; its hook line was disabled.", ES: "Espejo %q eliminado; se desactivo su linea del hook."},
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
}

// Yes reports whether answer is an affirmative reply in either language.
func Yes(answer string) bool {
	switch answer {
	case "y", "Y", "yes", "s", "S", "si", "sí":
		return true
	}
	return false
}

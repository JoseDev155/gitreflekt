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

package tui

import (
	"github.com/JoseDev155/gitreflekt/internal/config"
	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

func (m *model) prefItems() []string {
	return []string{
		i18n.T("prefs.language", m.settings.Language),
		i18n.T("prefs.syncmode", m.settings.SyncMode),
		i18n.T("prefs.gpgagent"),
	}
}

func (m *model) prefsKey(key string) {
	if key != "enter" {
		return
	}
	switch m.cursor {
	case 0:
		if m.settings.Language == string(i18n.ES) {
			m.settings.Language = string(i18n.EN)
		} else {
			m.settings.Language = string(i18n.ES)
		}
		i18n.Set(m.settings.Language)
		m.saveSettings()
	case 1:
		m.settings.SyncMode = nextMode(m.settings.SyncMode)
		m.saveSettings()
	case 2:
		path, err := config.GPGAgentConf()
		if err != nil {
			m.err = err
			return
		}
		changed, err := config.EnsureGPGAgentCache(path)
		if err != nil {
			m.err = err
			return
		}
		m.notice = i18n.T("gpg.unchanged", path)
		if changed {
			m.notice = i18n.T("gpg.updated", path)
		}
	}
}

func (m *model) saveSettings() {
	if err := m.paths.Ensure(); err != nil {
		m.err = err
		return
	}
	if m.err = config.SaveSettings(m.paths, m.settings); m.err == nil {
		m.notice = i18n.T("prefs.saved")
	}
}

func nextMode(mode config.SyncMode) config.SyncMode {
	switch mode {
	case config.SyncAuto:
		return config.SyncAsk
	case config.SyncAsk:
		return config.SyncManual
	default:
		return config.SyncAuto
	}
}

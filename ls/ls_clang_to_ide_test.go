// This file is part of arduino-language-server.
//
// Copyright 2022 ARDUINO SA (http://www.arduino.cc/)
//
// This software is released under the GNU Affero General Public License version 3,
// which covers the main part of arduino-language-server.
// The terms of this license can be found at:
// https://www.gnu.org/licenses/agpl-3.0.html
//
// You can be released from the requirements of the above licenses by purchasing
// a commercial license. Buying such a license is mandatory if you want to
// modify or otherwise use the software for commercial activities involving the
// Arduino software without disclosing the source code of your own applications.
// To purchase a commercial license, send an email to license@arduino.cc.
package ls

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.bug.st/lsp"
)

func TestClang2IdeSymbolTags(t *testing.T) {
	ls := &INOLanguageServer{}
	for _, test := range []struct {
		name string
		tags []lsp.SymbolTag
	}{
		{name: "deprecated", tags: []lsp.SymbolTag{lsp.SymbolTagDeprecated}},
		{name: "empty", tags: []lsp.SymbolTag{}},
		{name: "nil"},
	} {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.tags, ls.clang2IdeSymbolTags(nil, test.tags))
		})
	}
}

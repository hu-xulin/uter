/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
package service

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/uter-ai/uter/model"
)

// R2-01c: a billable row belonging to another provider must not be inherited
// merely because its model name matches the redirect target. A Uter Route
// alias billed against a foreign supplier's purchase price is a cross-provider
// price contamination and must stay unresolved so the publish gate fails.
func TestRound2AliasInheritanceRejectsForeignProviderRow(t *testing.T) {
	foreign := aliasTestBillableRow(t, "shared-model")
	foreign.Provider = "openai"
	foreign.ModelProvider = "openai"
	rows := []model.ChannelModelPricing{foreign}
	mapping := `{"alias-a":"shared-model"}`

	inherit, unresolved := resolveAliasPricingInheritance([]string{"alias-a"}, mapping, rows, "uterroute")

	assert.Empty(t, inherit,
		"same model name from a different provider must never be inherited")
	assert.Equal(t, []string{"alias-a"}, unresolved,
		"the alias must stay unresolved so publishing fails closed")
}

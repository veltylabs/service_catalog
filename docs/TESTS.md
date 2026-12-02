# Tests
| Test | Rule | Under |
|---|---|---|
| [TestTenant_ReadOtherTenantIsNotFound](../tests/catalog_test.go) | read | TestTenant_ReadOtherTenantIsNotFound |
| [TestService_DuplicateSkuRejected](../tests/catalog_test.go) | unique sku | TestService_DuplicateSkuRejected |
| [TestService_FindBySkuFilter](../tests/catalog_test.go) | filter sku | TestService_FindBySkuFilter |
| [TestSpecialty_DeleteInUseRejected](../tests/catalog_test.go) | in use | TestSpecialty_DeleteInUseRejected |
| [TestReadModel_Currencies](../tests/currency_test.go) | read currencies | TestReadModel_Currencies |
| [TestMount_MatchesDefinition](../tests/conformance_test.go) | definition | TestMount_MatchesDefinition |
| [TestCurrencyValidation](../tests/currency_test.go) | currency validation | TestCurrencyValidation |
| [TestDemo_Valid](../tests/demo_test.go) | demo valid | TestDemo_Valid |
| [TestSentinelErrorKinds](../tests/error_test.go) | error kinds | TestSentinelErrorKinds |
| [TestSentinelErrorTexts](../tests/error_test.go) | error texts | TestSentinelErrorTexts |
| [TestItemsDeclaredOnFields](../tests/items_test.go) | field items | TestItemsDeclaredOnFields |
| [TestPricePending](../tests/price_pending_test.go) | price pending | TestPricePending |
| [TestServiceRecipe_LinesInOrder](../tests/recipe_test.go) | lines in order | TestServiceRecipe_LinesInOrder |
| [TestServiceRecipe_Rules](../tests/recipe_test.go) | recipe rules | TestServiceRecipe_Rules |
| [TestSeedLoad](../tests/seed_test.go) | seed load | TestSeedLoad |
| [TestMigrate_UpToDate_OnlyEnsuresTables](../tests/migrate_test.go) | con el esquema al día solo se aseguran las tablas | TestMigrate_UpToDate_OnlyEnsuresTables |
| [TestMigrate_NewField_AddsOnlyThatColumn](../tests/migrate_test.go) | un campo nuevo agrega solo esa columna | TestMigrate_NewField_AddsOnlyThatColumn |
| [TestMigrate_IntrospectionFails_ReturnsErrorAndStops](../tests/migrate_test.go) | si falla la introspección, la migración devuelve el error y se detiene | TestMigrate_IntrospectionFails_ReturnsErrorAndStops |
| [TestWriteMethods_PersistWhatTheyReturn](../tests/write_methods_test.go) | los métodos Go que escriben (importación, seed, migración) guardan con las reglas de la pantalla y lo guardado se lee | TestWriteMethods_PersistWhatTheyReturn |
| [TestSpecialty_OffersEveryActionToAgents](../tests/agent_tools_test.go) | especialidad ofrece sus 4 acciones a un agente; solo borrar pide confirmación; el color se nombra con la paleta | TestSpecialty_OffersEveryActionToAgents |

## Historias de IA (nivel 1, sin modelo)

Corren en la app que abre `SpecialtyModel` (`appkit.App.OpenToAgents`) y entrega `Given.AddColor`, `Given.SignInWithRole` y `Given.RoleThatCannotDelete`.

| Historia | Dice | Estado |
|---|---|---|
| [IA-CATALOG-01](../stories/ia_catalog_01_change_color.go) | Un agente cambia el color de Pediatría a Esmeralda nombrando ambos | 🟡 se corre al integrar en la app |
| [IA-CATALOG-02](../stories/ia_catalog_02_add_specialty.go) | Un agente agrega Kinesiología (KI) y aparece en la lista de Especialidades | 🟡 se corre al integrar en la app |
| [IA-CATALOG-03](../stories/ia_catalog_03_delete_asks_first.go) | Borrar una especialidad pide confirmación a la persona antes | 🟡 se corre al integrar en la app |
| [IA-CATALOG-04](../stories/ia_catalog_04_without_permission.go) | Sin permiso para borrar, el agente responde «sin permiso» y no cambia nada | 🟡 se corre al integrar en la app |
| [IA-CATALOG-05](../stories/ia_catalog_05_only_where_opened.go) | La pantalla de Servicios, que no está abierta a agentes, no les ofrece herramientas | 🟡 se corre al integrar en la app |

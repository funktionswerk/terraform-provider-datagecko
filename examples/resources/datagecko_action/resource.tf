resource "datagecko_action" "rows" {
  name             = "rows"
  description      = "Top rows of the day"
  parameter_set_id = datagecko_parameter_set.top_rows.id
  result_kind      = "table" # table, message, chart or parameters
  expires_after    = 120     # seconds a run may wait for a runner; at most 3600
}

# Answers with parameters: run once when a panel opens, to fill its form.
resource "datagecko_action" "rows_defaults" {
  name             = "rows_defaults"
  parameter_set_id = datagecko_parameter_set.top_rows.id
  result_kind      = "parameters"
  result_schema_id = datagecko_result_schema.top_rows_defaults.id
}

# What a prefill action answers with: the values a panel's form opens with.
resource "datagecko_result_schema" "top_rows_defaults" {
  name = "top_rows_defaults"
  schema = jsonencode({
    properties = {
      region = { type = "string" }
      limit  = { type = "integer" }
    }
  })
}

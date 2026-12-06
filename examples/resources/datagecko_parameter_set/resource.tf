# Written as text, not jsonencode(): property order is the order of the form's fields.
resource "datagecko_parameter_set" "top_rows" {
  name   = "top_rows"
  schema = <<-JSON
    {
      "properties": {
        "region": { "type": "string", "title": "Region" },
        "limit": { "type": "integer", "title": "Rows", "default": 10 }
      }
    }
  JSON
}

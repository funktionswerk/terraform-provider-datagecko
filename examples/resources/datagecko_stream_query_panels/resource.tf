# One datagecko_stream_query_panels per stream. Two on one stream overwrite each other on every apply.
resource "datagecko_stream_query_panels" "revenue" {
  stream_id = datagecko_stream.revenue.id

  panel {
    title = "Top rows"
    # The buttons, in order. Their actions share one parameter set: the panel's form.
    actions = [
      { action_id = datagecko_action.rows.id, label = "Show rows" },
    ]
    prefill_action_id = datagecko_action.rows_defaults.id
    parameters        = jsonencode({ limit = 10 }) # fixed; `dt` is datagecko's to fill
  }
}

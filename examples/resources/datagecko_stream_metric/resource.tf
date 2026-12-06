resource "datagecko_stream_metric" "revenue_coverage" {
  stream_id = datagecko_stream.revenue.id
  metric_id = datagecko_metric.coverage.id
  params = jsonencode({
    markers = [datagecko_series.deployed.id]
    target  = datagecko_series.delivery.id
  })
}

# A row of a type that judges a day can gate delivery: it then counts in the
# stream's verdict (POST /api/v1/streams/{id}/verdicts).
resource "datagecko_stream_metric" "revenue_due" {
  stream_id = datagecko_stream.revenue.id
  metric_id = datagecko_metric.due.id
  params    = jsonencode({ series = datagecko_series.delivery.id })
  gate      = true
}

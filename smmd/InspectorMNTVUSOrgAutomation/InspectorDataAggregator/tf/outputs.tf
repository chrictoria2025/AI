output "ddbtablearn" {
  description = "DynamoDB Table Arn"
  value       = aws_dynamodb_table.InspectorDataAggregator.arn
}
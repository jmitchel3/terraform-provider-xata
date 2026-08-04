output "project_id" {
  value = xata_project.example.id
}

output "main_branch_id" {
  value = xata_branch.main.id
}

output "dev_branch_id" {
  value = xata_branch.dev.id
}

output "dev_database_url" {
  value     = data.xata_branch_credentials.dev.connection_string
  sensitive = true
}

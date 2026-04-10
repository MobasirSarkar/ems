variable "db_url" {
  type    = string
  default = "postgres://ems_user:ems_password@localhost:5432/ems?sslmode=disable"
}

env "local" {
  src = "file://migrations"
  dev = "docker://postgres/18/dev"
  
  migration {
    dir = "file://migrations"
  }
}

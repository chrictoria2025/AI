provider "aws" {
  #default region
  region = "us-west-2"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

provider "aws" {
  #default region
  region = "us-west-2"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

provider "aws" {
  region = "us-east-1"
  alias  = "useast1"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

provider "aws" {
  region = "us-east-2"
  alias  = "useast2"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

provider "aws" {
  region = "us-west-1"
  alias  = "uswest1"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

provider "aws" {
  region = "ap-south-1"
  alias  = "apsouth1"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

provider "aws" {
  region = "ap-northeast-3"
  alias  = "apnortheast3"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

provider "aws" {
  region = "ap-northeast-2"
  alias  = "apnortheast2"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

provider "aws" {
  region = "ap-southeast-1"
  alias  = "apsoutheast1"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

provider "aws" {
  region = "ap-southeast-2"
  alias  = "apsoutheast2"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

provider "aws" {
  region = "ap-northeast-1"
  alias  = "apnortheast1"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

provider "aws" {
  region = "ca-central-1"
  alias  = "cacentral1"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

provider "aws" {
  region = "eu-central-1"
  alias  = "eucentral1"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

provider "aws" {
  region = "eu-west-1"
  alias  = "euwest1"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

provider "aws" {
  region = "eu-west-2"
  alias  = "euwest2"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

provider "aws" {
  region = "eu-west-3"
  alias  = "euwest3"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

provider "aws" {
  region = "eu-north-1"
  alias  = "eunorth1"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

provider "aws" {
  region = "sa-east-1"
  alias  = "saeast1"

  # assume_role{
  #   role_arn = "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole" #secops
  #   session_name = "tfcloudsession"
  # }
}

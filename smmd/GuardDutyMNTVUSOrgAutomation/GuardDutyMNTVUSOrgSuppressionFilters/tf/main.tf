terraform{
	required_providers{
		aws = {
			source = "hashicorp/aws"
			version = "~> 4.60.0"
		}
	}
}

resource "aws_guardduty_filter" "SuppressThreatAuthorizedUsersuswest2" {

    provider = aws

    detector_id = "f4bcfa077612f4045dd76f4629e3ebe7"
	  rank        = 1
    name        = "SuppressThreatAuthorizedUsers"
    action      = "ARCHIVE"
	  description = "Suppress Threats from Authorized Users"

    finding_criteria {

		criterion {
            field  = "resource.accessKeyDetails.userName"
            equals = ["AWSControlTowerExecution","maps-terraformAssumed"]
    }

	criterion {
      equals = ["false"]
      field      = "service.archived"
	}
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#useast1

resource "aws_guardduty_filter" "SuppressThreatAuthorizedUsersuseast1" {

    provider = aws.useast1

    detector_id = "4cbcfa07fa748153e791e87dc839ac27"
	  rank        = 1
    name        = "SuppressThreatAuthorizedUsers"
    action      = "ARCHIVE"
	  description = "Suppress Threats from Authorized Users"

    finding_criteria {

		criterion {
            field  = "resource.accessKeyDetails.userName"
            equals = ["AWSControlTowerExecution"]
    }

	criterion {
      equals = ["false"]
      field      = "service.archived"
	}
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#useast2

resource "aws_guardduty_filter" "SuppressThreatAuthorizedUsersuseast2" {

    provider = aws.useast2

    detector_id = "22bcfa08208de2a4e191017e1a60a4c8"
	  rank        = 1
    name        = "SuppressThreatAuthorizedUsers"
    action      = "ARCHIVE"
	  description = "Suppress Threats from Authorized Users"

    finding_criteria {

		criterion {
            field  = "resource.accessKeyDetails.userName"
            equals = ["AWSControlTowerExecution", "maps-terraformAssumed"]
    }

	criterion {
      equals = ["false"]
      field      = "service.archived"
	}
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#uswest1

resource "aws_guardduty_filter" "SuppressThreatAuthorizedUsersuswest1" {

    provider = aws.uswest1

    detector_id = "a8bcfa0994de3b52eb1ede93657908e0"
	  rank        = 1
    name        = "SuppressThreatAuthorizedUsers"
    action      = "ARCHIVE"
	  description = "Suppress Threats from Authorized Users"

    finding_criteria {

		criterion {
            field  = "resource.accessKeyDetails.userName"
            equals = ["AWSControlTowerExecution"]
    }

	criterion {
      equals = ["false"]
      field      = "service.archived"
	}
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#apsouth1

resource "aws_guardduty_filter" "SuppressThreatAuthorizedUsersapsouth1" {

    provider = aws.apsouth1

    detector_id = "aabcfa1ec40890109b132f6caa2d9038"
	  rank        = 1
    name        = "SuppressThreatAuthorizedUsers"
    action      = "ARCHIVE"
	  description = "Suppress Threats from Authorized Users"

    finding_criteria {

		criterion {
            field  = "resource.accessKeyDetails.userName"
            equals = ["AWSControlTowerExecution"]
    }

	criterion {
      equals = ["false"]
      field      = "service.archived"
	}
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#apnortheast3

resource "aws_guardduty_filter" "SuppressThreatAuthorizedUsersapnortheast3" {

    provider = aws.apnortheast3

    detector_id = "d8bcfb4dd09ff9d2bb2197f45d32d40c"
	  rank        = 1
    name        = "SuppressThreatAuthorizedUsers"
    action      = "ARCHIVE"
	  description = "Suppress Threats from Authorized Users"

    finding_criteria {

		criterion {
            field  = "resource.accessKeyDetails.userName"
            equals = ["AWSControlTowerExecution"]
    }

	criterion {
      equals = ["false"]
      field      = "service.archived"
	}
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#apnortheast2

resource "aws_guardduty_filter" "SuppressThreatAuthorizedUsersapnortheast2" {

    provider = aws.apnortheast2

    detector_id = "acbcfa1ea8eb4a0f8fd0493cf9fc4436"
	  rank        = 1
    name        = "SuppressThreatAuthorizedUsers"
    action      = "ARCHIVE"
	  description = "Suppress Threats from Authorized Users"

    finding_criteria {

		criterion {
            field  = "resource.accessKeyDetails.userName"
            equals = ["AWSControlTowerExecution"]
    }

	criterion {
      equals = ["false"]
      field      = "service.archived"
	}
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#apsoutheast1

resource "aws_guardduty_filter" "SuppressThreatAuthorizedUsersapsoutheast1" {

    provider = aws.apsoutheast1

    detector_id = "1abcfa1ecb9cb6ca2c9dad659aa50ba0"
	  rank        = 1
    name        = "SuppressThreatAuthorizedUsers"
    action      = "ARCHIVE"
	  description = "Suppress Threats from Authorized Users"

    finding_criteria {

		criterion {
            field  = "resource.accessKeyDetails.userName"
            equals = ["AWSControlTowerExecution"]
    }

	criterion {
      equals = ["false"]
      field      = "service.archived"
	}
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#apsoutheast2

resource "aws_guardduty_filter" "SuppressThreatAuthorizedUsersapsoutheast2" {

    provider = aws.apsoutheast2

    detector_id = "a8bcfa1ed2633059dac013bf56b15a4f"
	  rank        = 1
    name        = "SuppressThreatAuthorizedUsers"
    action      = "ARCHIVE"
	  description = "Suppress Threats from Authorized Users"

    finding_criteria {

		criterion {
            field  = "resource.accessKeyDetails.userName"
            equals = ["AWSControlTowerExecution"]
    }

	criterion {
      equals = ["false"]
      field      = "service.archived"
	}
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#apnortheast1

resource "aws_guardduty_filter" "SuppressThreatAuthorizedUsersapnortheast1" {

    provider = aws.apnortheast1

    detector_id = "08bcfa1b98ed2f485beffbe864280795"
	  rank        = 1
    name        = "SuppressThreatAuthorizedUsers"
    action      = "ARCHIVE"
	  description = "Suppress Threats from Authorized Users"

    finding_criteria {

		criterion {
            field  = "resource.accessKeyDetails.userName"
            equals = ["AWSControlTowerExecution"]
    }

	criterion {
      equals = ["false"]
      field      = "service.archived"
	}
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#cacentral1

resource "aws_guardduty_filter" "SuppressThreatAuthorizedUserscacentral1" {

    provider = aws.cacentral1

    detector_id = "3ebcfa1ed52348b5834219346271fa71"
	  rank        = 1
    name        = "SuppressThreatAuthorizedUsers"
    action      = "ARCHIVE"
	  description = "Suppress Threats from Authorized Users"

    finding_criteria {

		criterion {
            field  = "resource.accessKeyDetails.userName"
            equals = ["AWSControlTowerExecution","maps-terraformAssumed"]
    }

	criterion {
      equals = ["false"]
      field      = "service.archived"
	}
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#eucentral1

resource "aws_guardduty_filter" "SuppressThreatAuthorizedUserseucentral1" {

    provider = aws.eucentral1

    detector_id = "90bcfa1ed98dc174be6469dbd67e4272"
	  rank        = 1
    name        = "SuppressThreatAuthorizedUsers"
    action      = "ARCHIVE"
	  description = "Suppress Threats from Authorized Users"

    finding_criteria {

		criterion {
            field  = "resource.accessKeyDetails.userName"
            equals = ["AWSControlTowerExecution"]
    }

	criterion {
      equals = ["false"]
      field      = "service.archived"
	}
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#euwest1

resource "aws_guardduty_filter" "SuppressThreatAuthorizedUserseuwest1" {

    provider = aws.euwest1

    detector_id = "8abcfa1ee3d123a16d068a67fffb874d"
	  rank        = 1
    name        = "SuppressThreatAuthorizedUsers"
    action      = "ARCHIVE"
	  description = "Suppress Threats from Authorized Users"

    finding_criteria {

		criterion {
            field  = "resource.accessKeyDetails.userName"
            equals = ["AWSControlTowerExecution"]
    }

	criterion {
      equals = ["false"]
      field      = "service.archived"
	}
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#euwest2

resource "aws_guardduty_filter" "SuppressThreatAuthorizedUserseuwest2" {

    provider = aws.euwest2

    detector_id = "68bcfa1ee7f1279a0690357f6999725c"
	  rank        = 1
    name        = "SuppressThreatAuthorizedUsers"
    action      = "ARCHIVE"
	  description = "Suppress Threats from Authorized Users"

    finding_criteria {

		criterion {
            field  = "resource.accessKeyDetails.userName"
            equals = ["AWSControlTowerExecution"]
    }

	criterion {
      equals = ["false"]
      field      = "service.archived"
	}
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#euwest3

resource "aws_guardduty_filter" "SuppressThreatAuthorizedUserseuwest3" {

    provider = aws.euwest3

    detector_id = "8cbcfa1eecc96a42b1c0066abe20fb17"
	  rank        = 1
    name        = "SuppressThreatAuthorizedUsers"
    action      = "ARCHIVE"
	  description = "Suppress Threats from Authorized Users"

    finding_criteria {

		criterion {
            field  = "resource.accessKeyDetails.userName"
            equals = ["AWSControlTowerExecution"]
    }

	criterion {
      equals = ["false"]
      field      = "service.archived"
	}
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#eunorth1

resource "aws_guardduty_filter" "SuppressThreatAuthorizedUserseunorth1" {

    provider = aws.eunorth1

    detector_id = "80bcfa1ede040860ee9a11b17797e877"
	  rank        = 1
    name        = "SuppressThreatAuthorizedUsers"
    action      = "ARCHIVE"
	  description = "Suppress Threats from Authorized Users"

    finding_criteria {

		criterion {
            field  = "resource.accessKeyDetails.userName"
            equals = ["AWSControlTowerExecution"]
    }

	criterion {
      equals = ["false"]
      field      = "service.archived"
	}
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#saeast1

resource "aws_guardduty_filter" "SuppressThreatAuthorizedUserssaeast1" {

    provider = aws.saeast1

    detector_id = "60bcfa1ef4dc741907f9f6033a595537"
	  rank        = 1
    name        = "SuppressThreatAuthorizedUsers"
    action      = "ARCHIVE"
	  description = "Suppress Threats from Authorized Users"

    finding_criteria {

		criterion {
            field  = "resource.accessKeyDetails.userName"
            equals = ["AWSControlTowerExecution"]
    }

	criterion {
      equals = ["false"]
      field      = "service.archived"
	}
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#us-west-2 gd filters
resource "aws_guardduty_filter" "EC2PortScanNexposeuswest2" {
	provider = aws

	detector_id = "f4bcfa077612f4045dd76f4629e3ebe7"
	rank        = 2
  name        = "SuppressEC2PortScanNexpose"
  action      = "ARCHIVE"
	description = "Authorized Secops scanner activity"

	finding_criteria {

		criterion {
      field  = "resource.instanceDetails.tags.key"
      equals = ["Name"]
    }

		criterion {
      field      = "resource.instanceDetails.tags.value"
      equals = ["w8nexpos100aop1", "w8nexpos101aop1", "w1nexpos100aop1"]
    }

		criterion {
      equals = ["false"]
      field      = "service.archived"
		}
  }

	tags = {
    ManagedBy = var.managedby #"Terraform Cloud"
    VCS = var.vcs #"github.com"
    RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutySuppressionFilters.git"
    TerraformOrg = var.tforg #"surveymonkey-global-it"
    TerraformWorkspace = var.tfworkspace #"GuardDutySuppressionFilters"
    Manager = var.manager #"abanerjee"
  }
}

#eu-west-1 gd filter
resource "aws_guardduty_filter" "EC2PortScanNexposeeuwest1" {
	provider = aws.euwest1

	detector_id = "8abcfa1ee3d123a16d068a67fffb874d"
	rank        = 2
  name        = "SuppressEC2PortScanNexpose"
  action      = "ARCHIVE"
	description = "Authorized Secops scanner activity"

	finding_criteria {

		criterion {
      field  = "resource.instanceDetails.tags.key"
      equals = ["Name"]
    }

		criterion {
      field      = "resource.instanceDetails.tags.value"
      equals = ["e8nexpos100aop1", "e8nexpos101aop1", "e1nexpos100aop1" ]
    }

		criterion {
      equals = ["false"]
      field      = "service.archived"
		}
  }

	tags = {
    ManagedBy = var.managedby #"Terraform Cloud"
    VCS = var.vcs #"github.com"
    RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutySuppressionFilters.git"
    TerraformOrg = var.tforg #"surveymonkey-global-it"
    TerraformWorkspace = var.tfworkspace #"GuardDutySuppressionFilters"
    Manager = var.manager #"abanerjee"
  }
}

#Suppress legacy EDW account 494718312991 us-west-1 type UnauthorizedAccess:S3/TorIPCaller
#userName responseweb s3BucketDetails name sm-fileupload
#title API PutObject was invoked from a Tor exit node.
resource "aws_guardduty_filter" "SmFileUploadS3PutObjectTorIPCalleruswest1" {
	provider = aws.uswest1

	detector_id = "a8bcfa0994de3b52eb1ede93657908e0"
	rank        = 2
  name        = "SmFileUploadS3TorIPCalleruswest1"
  action      = "ARCHIVE"
	description = "API PutObject was invoked from a Tor exit node to S3 bucket sm-fileupload"

	finding_criteria {

		criterion {
      field  = "resource.accessKeyDetails.userName"
      equals = ["responseweb"]
    }

		criterion {
      field      = "resource.s3BucketDetails.name"
      equals = ["sm-fileupload"]
    }

    criterion {
      field      = "service.action.awsApiCallAction.api"
      equals = ["PutObject"]
    }

		criterion {
      equals = ["false"]
      field      = "service.archived"
		}
  }

	tags = {
    ManagedBy = var.managedby #"Terraform Cloud"
    VCS = var.vcs #"github.com"
    RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutySuppressionFilters.git"
    TerraformOrg = var.tforg #"surveymonkey-global-it"
    TerraformWorkspace = var.tfworkspace #"GuardDutySuppressionFilters"
    Manager = var.manager #"abanerjee"
  }
}

#us-west-2 gd filter for suppressing DefenseEvasion:EC2/UnusualDNSResolver
resource "aws_guardduty_filter" "EC2UnusualDNSResolverW8uswest2" {
	provider = aws

	detector_id = "f4bcfa077612f4045dd76f4629e3ebe7"
	rank        = 3
  name        = "EC2UnusualDNSResolverW8uswest2"
  action      = "ARCHIVE"
	description = "Known resolver activity"

	finding_criteria {

		criterion {
      field  = "accountId"
      equals = ["027213543997"]
    }

		criterion {
      field      = "type"
      equals = ["DefenseEvasion:EC2/UnusualDNSResolver"]
    }

		criterion {
      equals = ["false"]
      field      = "service.archived"
		}
  }

	tags = {
    ManagedBy = var.managedby #"Terraform Cloud"
    VCS = var.vcs #"github.com"
    RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutySuppressionFilters.git"
    TerraformOrg = var.tforg #"surveymonkey-global-it"
    TerraformWorkspace = var.tfworkspace #"GuardDutySuppressionFilters"
    Manager = var.manager #"abanerjee"
  }
}

#us-west-2 gd filter for suppressing all S3 findings for public buckets
resource "aws_guardduty_filter" "S3PublicBucketSuppressuswest2" {
	provider = aws

	detector_id = "f4bcfa077612f4045dd76f4629e3ebe7"
	rank        = 4
  name        = "S3PublicBucketSuppressuswest2"
  action      = "ARCHIVE"
	description = "Suppress S3 findings for S3 buckets with Effective Permissions Public"

	finding_criteria {

		criterion {
      field  = "resource.s3BucketDetails.publicAccess.effectivePermission"
      equals = ["PUBLIC"]
    }

		criterion {
      field      = "type"
      equals = [
        "Discovery:S3/TorIPCaller",
        "Discovery:S3/AnomalousBehavior",
        "Discovery:S3/MaliciousIPCaller",
        "Discovery:S3/MaliciousIPCaller.Custom"
      ]
    }

		criterion {
      equals = ["false"]
      field      = "service.archived"
		}
  }

	tags = {
    ManagedBy = var.managedby #"Terraform Cloud"
    VCS = var.vcs #"github.com"
    RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutySuppressionFilters.git"
    TerraformOrg = var.tforg #"surveymonkey-global-it"
    TerraformWorkspace = var.tfworkspace #"GuardDutySuppressionFilters"
    Manager = var.manager #"abanerjee"
  }
}

#us-west-1 gd filter for suppressing all S3 findings for public buckets
resource "aws_guardduty_filter" "S3PublicBucketSuppressuswest1" {
	provider = aws.uswest1

	detector_id = "a8bcfa0994de3b52eb1ede93657908e0"
	rank        = 3
  name        = "S3PublicBucketSuppressuswest1"
  action      = "ARCHIVE"
	description = "Suppress S3 findings for S3 buckets with Effective Permissions Public"

	finding_criteria {

		criterion {
      field  = "resource.s3BucketDetails.publicAccess.effectivePermission"
      equals = ["PUBLIC"]
    }

		criterion {
      field      = "type"
      equals = [
        "Discovery:S3/TorIPCaller",
        "Discovery:S3/AnomalousBehavior",
        "Discovery:S3/MaliciousIPCaller",
        "Discovery:S3/MaliciousIPCaller.Custom"
      ]
    }

		criterion {
      equals = ["false"]
      field      = "service.archived"
		}
  }

	tags = {
    ManagedBy = var.managedby #"Terraform Cloud"
    VCS = var.vcs #"github.com"
    RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutySuppressionFilters.git"
    TerraformOrg = var.tforg #"surveymonkey-global-it"
    TerraformWorkspace = var.tfworkspace #"GuardDutySuppressionFilters"
    Manager = var.manager #"abanerjee"
  }
}

#eu-west-1 gd filter for suppressing all S3 findings for public buckets
resource "aws_guardduty_filter" "S3PublicBucketSuppresseuwest1" {
	provider = aws.euwest1

	detector_id = "8abcfa1ee3d123a16d068a67fffb874d"
	rank        = 3
  name        = "S3PublicBucketSuppresseuwest1"
  action      = "ARCHIVE"
	description = "Suppress S3 findings for S3 buckets with Effective Permissions Public"

	finding_criteria {

		criterion {
      field  = "resource.s3BucketDetails.publicAccess.effectivePermission"
      equals = ["PUBLIC"]
    }

		criterion {
      field      = "type"
      equals = [
        "Discovery:S3/TorIPCaller",
        "Discovery:S3/AnomalousBehavior",
        "Discovery:S3/MaliciousIPCaller",
        "Discovery:S3/MaliciousIPCaller.Custom"
      ]
    }

		criterion {
      equals = ["false"]
      field      = "service.archived"
		}
  }

	tags = {
    ManagedBy = var.managedby #"Terraform Cloud"
    VCS = var.vcs #"github.com"
    RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutySuppressionFilters.git"
    TerraformOrg = var.tforg #"surveymonkey-global-it"
    TerraformWorkspace = var.tfworkspace #"GuardDutySuppressionFilters"
    Manager = var.manager #"abanerjee"
  }
}

#Suppress legacy SM-Assets account 347104431733 us-east-1 type UnauthorizedAccess:S3/TorIPCaller
#userName eng-prod s3BucketDetails name surveymonkey-assets
#title API PutObject was invoked from a Tor exit node.
resource "aws_guardduty_filter" "SmAssetsS3PutObjectTorIPCalleruseast1" {
	provider = aws.useast1

	detector_id = "4cbcfa07fa748153e791e87dc839ac27"
	rank        = 2
  name        = "SmAssetsS3PutObjectTorIPCalleruseast1"
  action      = "ARCHIVE"
	description = "API PutObject was invoked from a Tor exit node to S3 bucket surveymonkey-assets"

	finding_criteria {

		criterion {
      field  = "resource.accessKeyDetails.userName"
      equals = ["eng-prod"]
    }

		criterion {
      field      = "resource.s3BucketDetails.name"
      equals = ["surveymonkey-assets"]
    }

    criterion {
      field      = "service.action.awsApiCallAction.api"
      equals = ["PutObject"]
    }

		criterion {
      equals = ["false"]
      field      = "service.archived"
		}
  }

	tags = {
    ManagedBy = var.managedby #"Terraform Cloud"
    VCS = var.vcs #"github.com"
    RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutySuppressionFilters.git"
    TerraformOrg = var.tforg #"surveymonkey-global-it"
    TerraformWorkspace = var.tfworkspace #"GuardDutySuppressionFilters"
    Manager = var.manager #"abanerjee"
  }
}

#us-west-2 gd filter for suppressing DefenseEvasion:EC2/UnusualDNSResolver
resource "aws_guardduty_filter" "EC2UnusualDNSResolveruseast2" {
	provider = aws.useast2

	detector_id = "22bcfa08208de2a4e191017e1a60a4c8"
	rank        = 2
  name        = "EC2UnusualDNSResolveruseast2"
  action      = "ARCHIVE"
	description = "Known resolver activity"

	finding_criteria {

		criterion {
      field  = "accountId"
      equals = ["027213543997"]
    }

		criterion {
      field      = "type"
      equals = ["DefenseEvasion:EC2/UnusualDNSResolver"]
    }

    criterion {
      field = "service.action.networkConnectionAction.remoteIpDetails.ipAddressV4"
      equals = ["202.12.27.33", "199.7.83.42"] 
    }

		criterion {
      equals = ["false"]
      field      = "service.archived"
		}
  }

	tags = {
    ManagedBy = var.managedby #"Terraform Cloud"
    VCS = var.vcs #"github.com"
    RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutySuppressionFilters.git"
    TerraformOrg = var.tforg #"surveymonkey-global-it"
    TerraformWorkspace = var.tfworkspace #"GuardDutySuppressionFilters"
    Manager = var.manager #"abanerjee"
  }
}

#us-west-2 gd filter to suppress finding "type": "UnauthorizedAccess:EC2/SSHBruteForce" from MNTV nexpos scanner
#eg: https://momentiveai.atlassian.net/browse/SECHUB-5047 
resource "aws_guardduty_filter" "SSHBruteForceNexPosuswest2" {
  provider = aws

	detector_id = "f4bcfa077612f4045dd76f4629e3ebe7"
	rank        = 5
  name        = "SSHBruteForceNexPosuswest2"
  action      = "ARCHIVE"
	description = "Suppress SSH Brute Force findings originating from nexpos scanners remote IPs"

	finding_criteria {

    criterion {
      field      = "type"
      equals = ["UnauthorizedAccess:EC2/SSHBruteForce"]
    } 

    criterion {
      field  = "service.action.networkConnectionAction.remoteIpDetails.ipAddressV4"
      equals = [
        "10.37.32.12", #w1
        "10.36.36.23", #w8100
        "10.36.36.24"  #w8101
      ]
    }
  }
}

#ca-central-1 gd filter to suppress finding "type": "UnauthorizedAccess:EC2/SSHBruteForce" from MNTV nexpos scanner
#eg: https://momentiveai.atlassian.net/browse/SECHUB-5047 
resource "aws_guardduty_filter" "SSHBruteForceNexPoscacentral1" {
  provider = aws.cacentral1

	detector_id = "3ebcfa1ed52348b5834219346271fa71"
	rank        = 2
  name        = "SSHBruteForceNexPoscacentral1"
  action      = "ARCHIVE"
	description = "Suppress SSH Brute Force findings originating from nexpos scanners remote IPs"

	finding_criteria {

    criterion {
      field      = "type"
      equals = ["UnauthorizedAccess:EC2/SSHBruteForce"]
    } 

    criterion {
      field  = "service.action.networkConnectionAction.remoteIpDetails.ipAddressV4"
      equals = [
        "10.40.17.4", #c8
      ]
    }
  }
}

resource "aws_guardduty_filter" "SSHBruteForceNexPoseuwest1" {
  provider = aws.euwest1

	detector_id = "8abcfa1ee3d123a16d068a67fffb874d"
	rank        = 4
  name        = "SSHBruteForceNexPoseuwest1"
  action      = "ARCHIVE"
	description = "Suppress SSH Brute Force findings originating from nexpos scanners remote IPs"

	finding_criteria {

    criterion {
      field      = "type"
      equals = ["UnauthorizedAccess:EC2/SSHBruteForce"]
    } 

    criterion {
      field  = "service.action.networkConnectionAction.remoteIpDetails.ipAddressV4"
      equals = [
        "10.34.17.8", #e1
      ]
    }
  }
}

#us-west-2 gd filter to suppress finding "type": "Execution:Kubernetes/ExecInKubeSystemPod" for findings from following non prod accounts
#014357628630 874060213449 892098000145
#eg:https://momentiveai.atlassian.net/browse/SECHUB-5026

resource "aws_guardduty_filter" "SuppressExecInKubeSystemPodNonProduswest2" {
  provider = aws

	detector_id = "f4bcfa077612f4045dd76f4629e3ebe7"
	rank        = 6
  name        = "SuppressExecInKubeSystemPodNonProduswest2"
  action      = "ARCHIVE"
	description = "Suppress ExecInKubeSystemPod findings originating from non prod account clusters"

	finding_criteria {

    criterion {
      field      = "type"
      equals = ["Execution:Kubernetes/ExecInKubeSystemPod"]
    } 

    criterion {
      field  = "accountId"
      equals = [
        "892098000145", #mntv-us-proveng-np-01
        "874060213449", #mntv-us-proveng-stage-01
        "014357628630"  #mntv-us-proveng-dev-01
      ]
    }
  }
}

#suppress DefenseEvasion:EC2/UnusualDNSResolver ca-central-1
#eg:https://momentiveai.atlassian.net/browse/SECHUB-5068
resource "aws_guardduty_filter" "SuppressUnusualDNSResolvercacentral1" {
  provider = aws.cacentral1

	detector_id = "3ebcfa1ed52348b5834219346271fa71"
	rank        = 3
  name        = "SuppressUnusualDNSResolvercacentral1"
  action      = "ARCHIVE"
	description = "Suppress UnusualDNSResolver findings originating from ca-central-1"

	finding_criteria {

    criterion {
      field      = "type"
      equals = ["DefenseEvasion:EC2/UnusualDNSResolver"]
    } 
  }
}

#suppress low severity Stealth:S3/ServerAccessLoggingDisabled and Policy:S3/BucketBlockPublicAccessDisabled us-west-2
resource "aws_guardduty_filter" "SuppressS3SALAndBBPADisableduswest2" {
  provider = aws

	detector_id = "f4bcfa077612f4045dd76f4629e3ebe7"
	rank        = 7
  name        = "SuppressS3SALAndBBPADisableduswest2"
  action      = "ARCHIVE"
	description = "Suppress low severity Stealth:S3/ServerAccessLoggingDisabled and Policy:S3/BucketBlockPublicAccessDisabled us-west-2"

	finding_criteria {
     criterion {
      field      = "type"
      equals = ["Stealth:S3/ServerAccessLoggingDisabled", "Policy:S3/BucketBlockPublicAccessDisabled"]
    } 
  }
}

#suppress low severity Stealth:S3/ServerAccessLoggingDisabled and Policy:S3/BucketBlockPublicAccessDisabled ca-central-1
resource "aws_guardduty_filter" "SuppressS3SALAndBBPADisabledcacentral1" {
  provider = aws.cacentral1

	detector_id = "3ebcfa1ed52348b5834219346271fa71"
	rank        = 4
  name        = "SuppressS3SALAndBBPADisabledcacentral1"
  action      = "ARCHIVE"
	description = "Suppress low severity Stealth:S3/ServerAccessLoggingDisabled and Policy:S3/BucketBlockPublicAccessDisabled ca-central-1"

	finding_criteria {
     criterion {
      field      = "type"
      equals = ["Stealth:S3/ServerAccessLoggingDisabled", "Policy:S3/BucketBlockPublicAccessDisabled"]
    } 
  }
}

#suppress low severity Stealth:S3/ServerAccessLoggingDisabled and Policy:S3/BucketBlockPublicAccessDisabled eu-west-1
resource "aws_guardduty_filter" "SuppressS3SALAndBBPADisabledeuwest1" {
  provider = aws.euwest1

	detector_id = "8abcfa1ee3d123a16d068a67fffb874d"
	rank        = 5
  name        = "SuppressS3SALAndBBPADisabledeuwest1"
  action      = "ARCHIVE"
	description = "Suppress low severity Stealth:S3/ServerAccessLoggingDisabled and Policy:S3/BucketBlockPublicAccessDisabled euwest1"

	finding_criteria {
     criterion {
      field      = "type"
      equals = ["Stealth:S3/ServerAccessLoggingDisabled", "Policy:S3/BucketBlockPublicAccessDisabled"]
    } 
  }
}

#suppress low severity Stealth:S3/ServerAccessLoggingDisabled and Policy:S3/BucketBlockPublicAccessDisabled us-east-2
resource "aws_guardduty_filter" "SuppressS3SALAndBBPADisableduseast2" {
  provider = aws.useast2

	detector_id = "22bcfa08208de2a4e191017e1a60a4c8"
	rank        = 3
  name        = "SuppressS3SALAndBBPADisableduseast2"
  action      = "ARCHIVE"
	description = "Suppress low severity Stealth:S3/ServerAccessLoggingDisabled and Policy:S3/BucketBlockPublicAccessDisabled useast2"

	finding_criteria {
     criterion {
      field      = "type"
      equals = ["Stealth:S3/ServerAccessLoggingDisabled", "Policy:S3/BucketBlockPublicAccessDisabled"]
    } 
  }
}

#eu-west-1 suppress Recon:EC2/PortProbeUnprotectedPort "key": "kops.k8s.io/instancegroup","value": "ingress" findings based on GFPPLAT-1670
resource "aws_guardduty_filter" "SuppressEC2PortProbeGFDk8singress" {
  provider = aws.euwest1

	detector_id = "8abcfa1ee3d123a16d068a67fffb874d"
	rank        = 6
  name        = "SuppressEC2PortProbeGFDk8singress"
  action      = "ARCHIVE"
	description = "Suppress low severity Recon:EC2/PortProbeUnprotectedPort for GFD k8s ingress"

	finding_criteria {
     criterion {
      field  = "resource.instanceDetails.tags.key"
      equals = ["kops.k8s.io/instancegroup"]
    }

		criterion {
      field      = "resource.instanceDetails.tags.value"
      equals = ["ingress"]
    }

    criterion {
      equals = ["false"]
      field      = "service.archived"
	  }
  }
}

#us-west-2 suppress PrivilegeEscalation:Kubernetes/PrivilegedContainer if username starts with AWSReservedSSO_eng-proveng
resource "aws_guardduty_filter" "SuppressEksPrivEscContProvEngSSOUseruswest2" {
  provider = aws

	detector_id = "f4bcfa077612f4045dd76f4629e3ebe7"
	rank        = 8
  name        = "SuppressEksPrivEscContProvEngSSOUseruswest2"
  action      = "ARCHIVE"
	description = "Suppress PrivilegeEscalation:Kubernetes/PrivilegedContainer if username starts with AWSReservedSSO_eng-proveng us-west-2"

	finding_criteria {
     criterion {
      field      = "type"
      equals = ["PrivilegeEscalation:Kubernetes/PrivilegedContainer"]
    }

    #specific image that the tool "Lens" used by Cloud Solutions use
    #might need update from time to time.
    criterion {
      field      = "resource.kubernetesDetails.kubernetesWorkloadDetails.containers.image"
      equals = ["docker.io/alpine:3.13"]
    }

    
  }
}

#eu-west-1 gd filter for suppressing DefenseEvasion:EC2/UnusualDNSResolver SEC-7293
resource "aws_guardduty_filter" "EC2UnusualDNSResolverE8euwest1" {
	provider = aws.euwest1

	detector_id = "8abcfa1ee3d123a16d068a67fffb874d"
	rank        = 7
  name        = "EC2UnusualDNSResolverE8euwest1"
  action      = "ARCHIVE"
	description = "NACL SG allows unrestricted outbound activity"

	finding_criteria {

		criterion {
      field  = "accountId"
      equals = ["027213543997"]
    }

		criterion {
      field      = "type"
      equals = ["DefenseEvasion:EC2/UnusualDNSResolver"]
    }

		criterion {
      equals = ["false"]
      field      = "service.archived"
		}
  }

	tags = {
    ManagedBy = var.managedby #"Terraform Cloud"
    VCS = var.vcs #"github.com"
    RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutySuppressionFilters.git"
    TerraformOrg = var.tforg #"surveymonkey-global-it"
    TerraformWorkspace = var.tfworkspace #"GuardDutySuppressionFilters"
    Manager = var.manager #"abanerjee"
  }
}

#us-east-2 gd filter for suppressing UnauthorizedAccess:IAMUser/InstanceCredentialExfiltration.InsideAWS 
#when remoteaccount is networkhub or an affiliated account and 
#username shipyard-general-us-west-dev-karpenter-role see: SEC-7294
resource "aws_guardduty_filter" "SuppressInstanceCredentialExfilNetHubuseast2" {

    provider = aws.useast2

    detector_id = "22bcfa08208de2a4e191017e1a60a4c8"
	  rank        = 4
    name        = "SuppressInstanceCredentialExfilNetHubuseast2"
    action      = "ARCHIVE"
	  description = "UnauthorizedAccess:IAMUser/InstanceCredentialExfiltration.InsideAWS when remoteaccount is affiliated"

    finding_criteria {

		criterion {
      field      = "type"
      equals = [ "UnauthorizedAccess:IAMUser/InstanceCredentialExfiltration.InsideAWS" ]
    }

    criterion {
      field      = "resource.accessKeyDetails.userName"
      equals = [ "shipyard-general-us-west-dev-karpenter-role" ]
    }

    criterion {
      field = "service.action.awsApiCallAction.remoteAccountDetails.affiliated"
      equals = ["true"]
    }

    criterion {
        equals = ["false"]
        field      = "service.archived"
    }
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#us-west-2 suppress all alerts from pentest hosts
resource "aws_guardduty_filter" "SuppressPenTestFindingsuswest2" {
  provider = aws

	detector_id = "f4bcfa077612f4045dd76f4629e3ebe7"
	rank        = 9
  name        = "SuppressPenTestFindingsuswest2"
  action      = "ARCHIVE"
	description = "Suppress pentest host alerts in us-west-2"

	finding_criteria {

    #pentest host details
    criterion {
      field      = "resource.instanceDetails.networkInterfaces.privateIpAddresses.privateIpAddress"
      equals = ["10.36.36.146"]
    }

  }
}


#us-west-2 gd filter for suppressing UnauthorizedAccess:IAMUser/InstanceCredentialExfiltration.InsideAWS 
#when remoteaccount is networkhub or an affiliated account and 
#username EMR_EC2_DefaultRole eg: https://surveymonkey.atlassian.net/browse/MLENG-2227
resource "aws_guardduty_filter" "SuppressInstanceCredentialExfilNetHubuswest2" {

    provider = aws

    detector_id = "f4bcfa077612f4045dd76f4629e3ebe7"
	  rank        = 10
    name        = "SuppressInstanceCredentialExfilNetHubuswest2"
    action      = "ARCHIVE"
	  description = "UnauthorizedAccess:IAMUser/InstanceCredentialExfiltration.InsideAWS when remoteaccount is affiliated"

    finding_criteria {

		criterion {
      field      = "type"
      equals = [ "UnauthorizedAccess:IAMUser/InstanceCredentialExfiltration.InsideAWS" ]
    }

    criterion {
      field      = "resource.accessKeyDetails.userName"
      equals = [ "EMR_EC2_DefaultRole", "sandbox-us-west-karpenter-role"]
    }

    criterion {
      field = "service.action.awsApiCallAction.remoteAccountDetails.affiliated"
      equals = ["true"]
    }

    criterion {
        equals = ["false"]
        field      = "service.archived"
    }
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}

#eu-west-1 gd filter for suppressing UnauthorizedAccess:IAMUser/InstanceCredentialExfiltration.InsideAWS 
#when remoteaccount is networkhub or an affiliated account and 
#username shipyard-general-us-west-prod-karpenter-role eg: https://surveymonkey.atlassian.net/browse/SECHUB-7745
resource "aws_guardduty_filter" "SuppressInstanceCredentialExfilNetHubeuwest1" {

    provider = aws.euwest1

    detector_id = "8abcfa1ee3d123a16d068a67fffb874d"
	  rank        = 8
    name        = "SuppressInstanceCredentialExfilNetHubeuwest1"
    action      = "ARCHIVE"
	  description = "UnauthorizedAccess:IAMUser/InstanceCredentialExfiltration.InsideAWS when remoteaccount is affiliated"

    finding_criteria {

		criterion {
      field      = "type"
      equals = [ "UnauthorizedAccess:IAMUser/InstanceCredentialExfiltration.InsideAWS" ]
    }

    criterion {
      field      = "resource.accessKeyDetails.userName"
      equals = [ "shipyard-general-us-west-prod-karpenter-role", "sandbox-us-west-karpenter-role", "shipyard-general-us-west-dev-karpenter-role", "shipyard-general-us-west-stage-karpenter-role"]
    }

    criterion {
      field = "service.action.awsApiCallAction.remoteAccountDetails.affiliated"
      equals = ["true"]
    }

    criterion {
        equals = ["false"]
        field      = "service.archived"
    }
  }

	tags = {
        ManagedBy = var.managedby #"Terraform Cloud"
        VCS = var.vcs #"github.com"
        RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/GuardDutyMNTVUSOrgSuppressionFilters.git"
        TerraformOrg = var.tforg #"surveymonkey-global-it"
        TerraformWorkspace = var.tfworkspace #"GuardDutyMNTVUSOrgSuppressionFilters"
        Manager = var.manager #"abanerjee"
  }
}


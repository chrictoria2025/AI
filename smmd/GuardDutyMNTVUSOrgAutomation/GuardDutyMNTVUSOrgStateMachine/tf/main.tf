#GuardDuty State Machine Pipeline
module "gdstatemachinepipeline" {
  source  = "app.terraform.io/surveymonkey-global-it/lambdapipeline/aws"
  version = "0.4.6"

  managedby   = var.managedby
  vcs         = var.vcs
  vcsrepourl  = var.vcsrepourl
  tforg       = var.tforg
  tfworkspace = var.tfworkspace
  manager     = var.manager

  projectname = var.projectid #"GuardDutyFindingsManagerStateMachine"
  s3logbucketname = var.s3logbucketname 
  s3logbucketprefix = var.s3logbucketprefix
  privileged_mode = false
  object_ownership = var.objownership

  cpiampolicy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = ["s3:Get*",
          "s3:Put*",
          "codebuild:*",
          "codedeploy:*",
          "cloudformation:*",
          "kms:*",
          "logs:*",
          "cloudwatch:*",
          "events:*",
          "iam:ListAttachedRolePolicies",
          "iam:ListInstanceProfiles",
          "iam:ListRoles",
          "states:*"
        ]
        Effect   = "Allow"
        Resource = "*"
      },
      {
        Action   = ["*"]
        Effect   = "Allow"
        Resource = "${var.connectionarn}"
      },
      {
        Action   = ["iam:PassRole"]
        Effect   = "Allow"
        Resource = "${module.gdstatemachinepipeline.deploycfrolearn}"
      }
    ]
  })

  cfiampolicy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = ["s3:*",
          "cloudformation:*",
          "iam:*",
          "codedeploy:*",
          "states:*",
          "logs:*"
        ]
        Effect   = "Allow"
        Resource = "*"
      }
    ]
  })

  lambdacodepipelinebucketname = var.statemachinepipelinebucketname

  cps3bucketpolicy = jsonencode({
    Version = "2012-10-17"
    Id      = "LambdaCodePipelineBucketPolicy"
    Statement = [
      {
        Sid    = "AllowPipelineRoles"
        Effect = "Allow"
        Principal = {
          AWS = ["${module.gdstatemachinepipeline.codepipelinerolearn}", "${module.gdstatemachinepipeline.codebuildrolearn}", "${module.gdstatemachinepipeline.codedeployrolearn}", "${module.gdstatemachinepipeline.deploycfrolearn}", "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole"]
        }
        Action = "s3:*"
        Resource = [
          "${module.gdstatemachinepipeline.codepipelines3bucketarn}",
          "${module.gdstatemachinepipeline.codepipelines3bucketarn}/*",
        ]
      },
      {
        Sid : "AllowSSLRequestsOnly",
        Effect : "Deny",
        Principal : "*",
        Action : "*",
        Resource : [
          "${module.gdstatemachinepipeline.codepipelines3bucketarn}",
          "${module.gdstatemachinepipeline.codepipelines3bucketarn}/*",
        ],
        Condition : {
          Bool : {
            "aws:SecureTransport" : "false"
          }
        }
      }
    ]
  })

  providertype            = var.providertype
  lambdareponame          = var.statemachinepipelinereponame
  lambdarepobranchtotrack = var.statemachinepipelinerepobranchtotrack
  connectionarn           = var.connectionarn

  region        = var.region
  awsaccountnum = var.awsaccountnum
  cbiampolicy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = ["s3:*",
          "logs:*",
          "s3:*",
          "kms:GenerateDataKey*",
          "kms:Encrypt",
          "kms:Decrypt",
          "states:*"
        ]
        Effect   = "Allow"
        Resource = "*"
      }
    ]
  })
  cdiampolicy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = ["cloudwatch:DescribeAlarms",
          "lambda:UpdateAlias",
          "lambda:GetAlias",
          "lambda:GetProvisionedConcurrencyConfig",
          "sns:Publish",
          "s3:GetObject",
          "s3:GetObjectVersion",
          "lambda:InvokeFunction",
          "states:*"
        ]
        Effect   = "Allow"
        Resource = "*"
      }
    ]
  })

  computetype    = var.computetype
  codebuildimage = var.codebuildimage
  envtype        = var.envtype
  imagepullcreds = var.imagepullcreds

}

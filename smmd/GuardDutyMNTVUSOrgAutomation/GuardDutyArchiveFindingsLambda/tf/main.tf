#GuardDuty Archive Findngs Lambda Pipeline
module "lambdapipeline" {
  source  = "app.terraform.io/surveymonkey-global-it/lambdapipeline/aws"
  version = "0.4.6"

  managedby   = var.managedby
  vcs         = var.vcs
  vcsrepourl  = var.vcsrepourl
  tforg       = var.tforg
  tfworkspace = var.tfworkspace
  manager     = var.manager

  projectname = var.projectname
  s3logbucketname = var.s3logbucketname
  s3logbucketprefix = "logs/${var.lambdapipelinebucketname}"
  privileged_mode = var.cbprivilegedmode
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
        Resource = "${module.lambdapipeline.deploycfrolearn}"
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
          "lambda:*",
          "logs:*"
        ]
        Effect   = "Allow"
        Resource = "*"
      }
    ]
  })

  lambdacodepipelinebucketname = var.lambdapipelinebucketname

  cps3bucketpolicy = jsonencode({
    Version = "2012-10-17"
    Id      = "LambdaCodePipelineBucketPolicy"
    Statement = [
      {
        Sid    = "AllowPipelineRoles"
        Effect = "Allow"
        Principal = {
          AWS = ["${module.lambdapipeline.codepipelinerolearn}", "${module.lambdapipeline.codebuildrolearn}", "${module.lambdapipeline.codedeployrolearn}", "${module.lambdapipeline.deploycfrolearn}", "arn:aws:iam::226349544664:role/tfcprovisioner"]
        }
        Action = "s3:*"
        Resource = [
          "${module.lambdapipeline.codepipelines3bucketarn}",
          "${module.lambdapipeline.codepipelines3bucketarn}/*",
        ]
      },
      {
        Sid : "AllowSSLRequestsOnly",
        Effect : "Deny",
        Principal : "*",
        Action : "*",
        Resource : [
          "${module.lambdapipeline.codepipelines3bucketarn}",
          "${module.lambdapipeline.codepipelines3bucketarn}/*",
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
  lambdareponame          = var.lambdapipelinereponame
  lambdarepobranchtotrack = var.lambdapipelinerepobranchtotrack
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

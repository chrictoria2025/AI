#GuardDuty State Machine Pipeline
module "lambdapipeline" {
  source  = "app.terraform.io/surveymonkey-global-it/lambdapipeline/aws"
  version = "0.4.6"

  managedby   = var.managedby
  vcs         = var.vcs
  vcsrepourl  = var.vcsrepourl
  tforg       = var.tforg
  tfworkspace = var.tfworkspace
  manager     = var.manager

  projectname = var.projectid
  s3logbucketname = var.s3logbucketname 
  s3logbucketprefix = var.s3logbucketprefix
  privileged_mode = false

  cpiampolicy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid = "AllowGetPutActionsOnCodePipelineBucket"
        Action = ["s3:Get*","s3:Put*", "s3:List*"]
        Effect = "Allow"
        Resource = [
          "${module.lambdapipeline.codepipelines3bucketarn}",
          "${module.lambdapipeline.codepipelines3bucketarn}/*",
        ]
      },
      {
        Sid = "AllowProjectCodeBuildAccess"
        Effect = "Allow"
        Action = ["codebuild:StartBuild", "codebuild:BatchGetBuilds"]
        Resource = ["arn:aws:codebuild:${var.region}:${var.awsaccountnum}:project/${var.projectid}"]
      },
      {
        Sid = "AllowCloudFormationSpecificAccess"
        Effect = "Allow"
        Action = ["cloudformation:DescribeStacks", "cloudformation:DescribeChangeSet", "cloudformation:CreateChangeSet", "cloudformation:ExecuteChangeSet"]
        Resource = ["arn:aws:cloudformation:${var.region}:${var.awsaccountnum}:stack/${var.projectid}-stack/*"]
      },
      {
        Action = [
          "iam:ListAttachedRolePolicies",
          "iam:ListInstanceProfiles",
          "iam:ListRoles"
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
        Sid = "AllowGetPutActionsOnCodePipelineBucket"
        Action = ["s3:Get*","s3:Put*", "s3:List*"]
        Effect = "Allow"
        Resource = [
          "${module.lambdapipeline.codepipelines3bucketarn}",
          "${module.lambdapipeline.codepipelines3bucketarn}/*",
        ]
      },
      {
        Sid = "OnlyAllowProjectCFStackAccess"
        Action = "cloudformation:*"
        Effect = "Allow"
        Resource = [
          "arn:aws:cloudformation:${var.region}:${var.awsaccountnum}:stack/${var.projectid}-stack",
          "arn:aws:cloudformation:${var.region}:${var.awsaccountnum}:changeSet/${var.projectid}-changeset/*",
          "arn:aws:cloudformation:${var.region}:aws:transform/Serverless-2016-10-31"
        ]
      },
      {
        Sid = "OnlyAllowProjectLambdaFunctionAccess"
        Action = "lambda:*"
        Effect = "Allow"
        Resource = [
          "arn:aws:lambda:${var.region}:${var.awsaccountnum}:function:${var.projectid}",
          "arn:aws:lambda:${var.region}:${var.awsaccountnum}:function:${var.projectid}:*"
        ]
      },
      {
        Sid = "OnlyAllowProjectCodeDeployAppAccess"
        Action = "codedeploy:*"
        Effect = "Allow"
        Resource = [
          "arn:aws:codedeploy:${var.region}:${var.awsaccountnum}:*:${var.projectid}*",
          "arn:aws:codedeploy:${var.region}:${var.awsaccountnum}:deploymentconfig:*"
        ]
      },
      {
        Sid = "IAMPermissionsforProjectRole"
        Effect = "Allow"
        Action = ["iam:Get*", "iam:Create*", "iam:Put*", "iam:List*", "iam:UpdateRoleDescription", "iam:DetachRolePolicy", "iam:AttachRolePolicy", "iam:UpdateDescription", "iam:DeleteRole"]
        Resource = [
          "arn:aws:iam::${var.awsaccountnum}:role/${var.projectid}*",
          "arn:aws:iam::${var.awsaccountnum}:role/${var.projectid}ExecutionRole"
        ]
      },
      {
        Sid = "IAMPassRole"
        Effect = "Allow"
        Action = ["iam:PassRole"]
        Resource = [
          "arn:aws:iam::597570362051:role/${var.projectid}ExecutionRole",
          "arn:aws:iam::597570362051:role/${var.projectid}-CodeDeployRole"
        ]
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
          AWS = ["${module.lambdapipeline.codepipelinerolearn}", "${module.lambdapipeline.codebuildrolearn}", "${module.lambdapipeline.codedeployrolearn}", "${module.lambdapipeline.deploycfrolearn}", "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole"]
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
  object_ownership = var.objownership

  region        = var.region
  awsaccountnum = var.awsaccountnum

  cbiampolicy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid = "AllowAllS3ActionsOnPipelineBucket"
        Action = "s3:*"
        Effect = "Allow"
        Resource = [
          "${module.lambdapipeline.codepipelines3bucketarn}",
          "${module.lambdapipeline.codepipelines3bucketarn}/*",
        ]
      },
      {
        Sid = "AllowKmsActionsOnS3key"
        Action = [
          "kms:GenerateDataKey*",
          "kms:Encrypt",
          "kms:Decrypt"
        ]
        Effect = "Allow"
        Resource = ["arn:aws:kms:${var.region}:${var.awsaccountnum}:alias/aws/s3"]
      },
      {
        Action = [
          "logs:*"
        ]
        Effect   = "Allow"
        Resource = "arn:aws:logs:${var.region}:${var.awsaccountnum}:log-group:/aws/codebuild/${var.projectid}:*"
      }
    ]
  })

  cdiampolicy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid = "AllowGetProvisionedConfig"
        Effect = "Allow"
        Action = "lambda:GetProvisionedConcurrencyConfig"
        Resource = "*"
      },
      {
        Action = [
          "lambda:UpdateAlias",
          "lambda:GetAlias"
        ]
        Effect   = "Allow"
        Resource = "arn:aws:lambda:${var.region}:${var.awsaccountnum}:function:${var.projectid}"
      }
    ]
  })

  computetype    = var.computetype
  codebuildimage = var.codebuildimage
  envtype        = var.envtype
  imagepullcreds = var.imagepullcreds

}

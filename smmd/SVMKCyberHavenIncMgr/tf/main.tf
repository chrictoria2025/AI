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
  s3logbucketprefix = "logs/${var.lambdacodepipelinebucketname}"
  privileged_mode = var.cbprivilegedmode
  object_ownership = var.objownership

  cpiampolicy = jsonencode({
    Version = "2012-10-17",
    Statement = [
      {
        Sid    = "codebuildWriteActions"
        Effect = "Allow"
        Action = [
          "codebuild:StartBuild"
        ]
        Resource = [
          "*"
        ]
      },
      {
        Sid    = "cloudformationReadActions"
        Effect = "Allow"
        Action = [
          "cloudformation:DescribeChangeSet",
          "cloudformation:DescribeStacks"
        ]
        Resource = [
          "*"
        ]
      },
      {
        Sid    = "codebuildReadActions"
        Effect = "Allow"
        Action = [
          "codebuild:BatchGetBuilds"
        ]
        Resource = [
          "*"
        ]
      },
      {
        Sid    = "kmsReadActions"
        Effect = "Allow"
        Action = [
          "kms:Decrypt",
          "kms:GenerateDataKey"
        ]
        Resource = [
          "*"
        ]
      },
      {
        Sid    = "codestarconnectionsReadActions"
        Effect = "Allow"
        Action = [
          "codestar-connections:UseConnection"
        ]
        Resource = [
          "${var.connectionarn}"
        ]
      },
      {
        Sid    = "s3PermissionsActions"
        Effect = "Allow",
        Action = [
          "s3:PutObjectAcl"
        ]
        Resource = [
          "${module.lambdapipeline.codepipelines3bucketarn}/*"
        ]
      },
      {
        Sid    = "cloudformationWriteActions"
        Effect = "Allow"
        Action = [
          "cloudformation:ExecuteChangeSet"
        ]
        Resource = [
          "*"
        ]
      },
      {
        Sid    = "cloudformationCreateActions"
        Effect = "Allow"
        Action = [
          "cloudformation:CreateChangeSet"
        ]
        Resource = [
          "*"
        ]
      },
      {
        Sid    = "s3ReadActions"
        Effect = "Allow"
        Action = [
          "s3:GetObject"
        ]
        Resource = [
          "${module.lambdapipeline.codepipelines3bucketarn}/*"
        ]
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
          "lambda:*",
          "cloudformation:*",
          "iam:*",
          "codedeploy:*",
          "sns:*",
          "events:*",
          "apigateway:*",
          "scheduler:*"
        ]
        Effect   = "Allow"
        Resource = "*"
      }
    ]
  })

  lambdacodepipelinebucketname = var.lambdacodepipelinebucketname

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
  lambdareponame          = var.lambdareponame
  lambdarepobranchtotrack = var.lambdarepobranchtotrack
  connectionarn           = var.connectionarn

  region        = var.region
  awsaccountnum = var.awsaccountnum
  
  cbiampolicy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid    = "kmsiamReadActions"
        Effect = "Allow"
        Action = [
          "kms:Decrypt",
          "kms:GenerateDataKey",
          "iam:Get*"
        ]
        Resource = [
          "*"
        ]
      },
      {
        Sid    = "logsCreateActions"
        Effect = "Allow"
        Action = [
          "logs:CreateLogGroup",
          "logs:CreateLogStream",
          "logs:PutLogEvents"
        ]
        Resource = [
          "*"
        ]
      },
      {
        Sid    = "s3Actions"
        Effect = "Allow"
        Action = [
          "s3:PutObject",
          "s3:GetObject"
        ]
        Resource = [
          "${module.lambdapipeline.codepipelines3bucketarn}",
          "${module.lambdapipeline.codepipelines3bucketarn}/*"
        ]
      },
      {
        Sid    = "ecrGetAuthorizationToken"
        Effect = "Allow"
        Action = [
          "ecr:GetAuthorizationToken"
        ]
        Resource = [
          #"arn:aws:ecr:${var.region}:${var.awsaccountnum}:repository/*"
          "*"
        ]
      }
    ]
  })

  cdiampolicy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = [
          "cloudwatch:DescribeAlarms",
          "lambda:UpdateAlias",
          "lambda:GetAlias",
          "lambda:GetProvisionedConcurrencyConfig",
          "sns:Publish",
          "s3:GetObject",
          "s3:GetObjectVersion",
          "lambda:InvokeFunction",
          "events:*"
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
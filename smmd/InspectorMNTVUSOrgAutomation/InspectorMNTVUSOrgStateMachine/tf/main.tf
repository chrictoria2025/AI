#Security Hub State Machine Pipeline
module "inspectorstatemachinepipeline" {
  source  = "app.terraform.io/surveymonkey-global-it/lambdapipeline/aws"
  version = "0.4.6"

  managedby   = var.managedby
  vcs         = var.vcs
  vcsrepourl  = var.vcsrepourl
  tforg       = var.tforg
  tfworkspace = var.tfworkspace
  manager     = var.manager

  projectname = var.projectid
  object_ownership = var.objownership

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
          "${module.inspectorstatemachinepipeline.codepipelines3bucketarn}",
          "${module.inspectorstatemachinepipeline.codepipelines3bucketarn}/*",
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
        Action = ["cloudformation:DescribeStacks", "cloudformation:DescribeChangeSet", "cloudformation:CreateChangeSet", "cloudformation:ExecuteChangeSet", "cloudformation:DeleteChangeSet"]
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
        Resource = "${module.inspectorstatemachinepipeline.deploycfrolearn}"
      }
    ]
  })

  cfiampolicy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid = "AllowLogsAccess"
        Effect = "Allow"
        Action = ["logs:DescribeLogGroups","logs:CreateLogGroup","logs:PutRetentionPolicy", "logs:DeleteLogGroup"]
        Resource = "*"
      },
      {
        Sid = "AllowGetPutActionsOnCodePipelineBucket"
        Action = ["s3:Get*","s3:Put*", "s3:List*"]
        Effect = "Allow"
        Resource = [
          "${module.inspectorstatemachinepipeline.codepipelines3bucketarn}",
          "${module.inspectorstatemachinepipeline.codepipelines3bucketarn}/*",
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
        Action = [
          "states:*"
        ]
        Effect   = "Allow"
        Resource = "arn:aws:states:${var.region}:${var.awsaccountnum}:stateMachine:*"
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
        Action = ["iam:Get*", "iam:Create*", "iam:Put*", "iam:List*", "iam:PassRole", "iam:DetachRolePolicy", "iam:DeleteRole", "iam:AttachRolePolicy"]
        Resource = [
          "arn:aws:iam::${var.awsaccountnum}:role/${var.projectid}*",
          "arn:aws:iam::${var.awsaccountnum}:role/InspectorFindingsManagerStateMachineRole"
        ]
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
          AWS = ["${module.inspectorstatemachinepipeline.codepipelinerolearn}", "${module.inspectorstatemachinepipeline.codebuildrolearn}", "${module.inspectorstatemachinepipeline.codedeployrolearn}", "${module.inspectorstatemachinepipeline.deploycfrolearn}", "arn:aws:iam::597570362051:role/maps-SecOpsTerraformCloudAssumeRole"]
        }
        Action = "s3:*"
        Resource = [
          "${module.inspectorstatemachinepipeline.codepipelines3bucketarn}",
          "${module.inspectorstatemachinepipeline.codepipelines3bucketarn}/*",
        ]
      },
      {
        Sid : "AllowSSLRequestsOnly",
        Effect : "Deny",
        Principal : "*",
        Action : "*",
        Resource : [
          "${module.inspectorstatemachinepipeline.codepipelines3bucketarn}",
          "${module.inspectorstatemachinepipeline.codepipelines3bucketarn}/*",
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
        Sid = "AllowAllS3ActionsOnPipelineBucket"
        Action = "s3:*"
        Effect = "Allow"
        Resource = [
          "${module.inspectorstatemachinepipeline.codepipelines3bucketarn}",
          "${module.inspectorstatemachinepipeline.codepipelines3bucketarn}/*",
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
        Action = [
          "states:*"
        ]
        Effect   = "Allow"
        Resource = "arn:aws:states:${var.region}:${var.awsaccountnum}:stateMachine:*"
      }
    ]
  })

  computetype    = var.computetype
  codebuildimage = var.codebuildimage
  envtype        = var.envtype
  imagepullcreds = var.imagepullcreds
  

}

#IAM Policy to invoke Inspector Findings Manager State Machine
resource "aws_iam_policy" "InspFindingsMgrStateMachineStartExecPolicy" {
  name        = "InspFindingsMgrStateMachineStartExecPolicy"
  path        = "/"
  description = "This policy grants access to start execution of Inspector Findings Manager State Machine."

  # Terraform's "jsonencode" function converts a
  # Terraform expression result to valid JSON syntax.
  policy = jsonencode({
    "Version": "2012-10-17",
    "Statement": [
      {
        "Action": [
          "states:StartExecution"
        ],
        "Effect": "Allow",
        "Resource": [
            "arn:aws:states:us-west-2:597570362051:stateMachine:InspectorFindingsManagerStateMachine-EFIFeUqZs5bD"
        ] 
      }
    ]
  })
}

#IAM Role that grants access to eventbridge to start execution of Inspector Findings Manager State Machine
resource "aws_iam_role" "InspFindingsMgrStateMachineStartExecRole" {
  name = "InspFindingsMgrStateMachineStartExecRole"

  # Terraform's "jsonencode" function converts a
  # Terraform expression result to valid JSON syntax.
  assume_role_policy = jsonencode({
    "Version": "2012-10-17",
    "Statement": [
      {
        "Action": "sts:AssumeRole",
        "Effect": "Allow",
        "Sid": "AllowEbruleToAssumeRole",
        "Principal": {
          "Service": "events.amazonaws.com"
        },
        "Condition": {
            "StringEquals": {
                "aws:SourceAccount": [
                    "${var.awsaccountnum}"
                ]
            }
        }
      }
    ]
  })
}

resource "aws_iam_role_policy_attachment" "InspFindingsMgrStateMachineStartExecRoleRolePolicyAttachment" {
  role       = aws_iam_role.InspFindingsMgrStateMachineStartExecRole.name
  policy_arn = aws_iam_policy.InspFindingsMgrStateMachineStartExecPolicy.arn
}

#create an eventbridge rule and target the state machine
resource "aws_cloudwatch_event_rule" "SvmkSecopsSechubInspFindToSM" {
  name        = "svmk-secops-sechub-inspector-findings-to-sm"
  description = "Send Inspector findings to Inspector findings manager state machine"
  role_arn = aws_iam_role.InspFindingsMgrStateMachineStartExecRole.arn
  event_pattern = jsonencode({
  "detail": {
    "findings": {
      "ProductArn": ["arn:aws:securityhub:us-east-1::product/aws/inspector", "arn:aws:securityhub:us-east-2::product/aws/inspector", "arn:aws:securityhub:us-west-1::product/aws/inspector", "arn:aws:securityhub:us-west-2::product/aws/inspector", "arn:aws:securityhub:ap-south-1::product/aws/inspector", "arn:aws:securityhub:ap-northeast-3::product/aws/inspector", "arn:aws:securityhub:ap-northeast-2::product/aws/inspector", "arn:aws:securityhub:ap-northeast-1::product/aws/inspector", "arn:aws:securityhub:ap-southeast-1::product/aws/inspector", "arn:aws:securityhub:ap-southeast-2::product/aws/inspector", "arn:aws:securityhub:ca-central-1::product/aws/inspector", "arn:aws:securityhub:eu-central-1::product/aws/inspector", "arn:aws:securityhub:eu-west-1::product/aws/inspector", "arn:aws:securityhub:eu-west-2::product/aws/inspector", "arn:aws:securityhub:eu-west-3::product/aws/inspector", "arn:aws:securityhub:eu-north-1::product/aws/inspector", "arn:aws:securityhub:sa-east-1::product/aws/inspector"],
      "RecordState": ["ACTIVE"],
      "Title": [{"prefix": "CWE"}],
      "Severity": {
        "Label": ["CRITICAL","HIGH"]
      },
      "Workflow": {
        "Status": ["NEW"]
      }
    }
  },
  "detail-type": ["Security Hub Findings - Imported"],
  "source": ["aws.securityhub"]
})

  tags = {
      managedby   = var.managedby
      vcs         = var.vcs
      vcsrepourl  = var.vcsrepourl
      tforg       = var.tforg
      tfworkspace = var.tfworkspace
      manager     = var.manager
  }
}

#Eventbridge Rule Target
resource "aws_cloudwatch_event_target" "SvmkSecopsSechubInspFindToSMTarget" {
  rule      = aws_cloudwatch_event_rule.SvmkSecopsSechubInspFindToSM.name
  arn       = "arn:aws:states:us-west-2:597570362051:stateMachine:InspectorFindingsManagerStateMachine-EFIFeUqZs5bD"
  role_arn = aws_iam_role.InspFindingsMgrStateMachineStartExecRole.arn
}


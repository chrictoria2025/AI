module "ecspipeline"{
  source  = "app.terraform.io/surveymonkey-global-it/ecsfargate-pipeline/aws"
  version = "0.3.9"
  
  managedby   = var.managedby
  vcs         = var.vcs
  vcsrepourl  = var.vcsrepourl
  tforg       = var.tforg
  tfworkspace = var.tfworkspace
  manager     = var.manager

  ecrreponame = var.ecrreponame
  projectname = var.projectname 
  codepipelinebucketname = var.codepipelinebucketname
  s3logbucketname = var.s3logbucketname
  s3logbucketprefix = var.s3logbucketprefix
  versioningstatus = var.versioningstatus
  objectownership = var.objectownership
  region = var.region
  awsaccountnum = var.awsaccountnum 
  ecsbluegreendeployment = var.ecsbluegreendeployment
  codestarconnectionarn = var.codestarconn 
  reponame = var.reponame
  repobranch = var.repobranch
  ecsclustername = var.ecsclustername
  ecsservicename = "${var.projectname}-Service" #doesn't matter ecs standard setup
  privmode = true
  computetype = "BUILD_GENERAL1_MEDIUM"
  image = "aws/codebuild/amazonlinux-aarch64-standard:3.0"
  envtype = "ARM_CONTAINER"
  imgcreds = "CODEBUILD"
  family = "chrishostsecuritytesttask"
  osfam = "LINUX"
  cpuarch = "ARM64"
  cdiampolicy = jsonencode({
    "Version": "2012-10-17",
      "Statement":[
        {
              "Sid": "Deny",
              "Effect" : "Deny",
              "Actions": [
                  "*"
              ],
              "Resource": [
                "*"
              ]
          },
      ]
  })

  cpiampolicy = jsonencode({
      "Version": "2012-10-17",
      "Statement":[
          {
              "Sid": "AllowS3ActionsPipelineBucket",
              "Effect" : "Allow",
              "Action": [
                  "s3:Get*",
                  "s3:ListBucket",
                  "s3:Put*"
              ],
              "Resource": [
                "${module.ecspipeline.codepipelinebucketarn}",
                "${module.ecspipeline.codepipelinebucketarn}/*"
                ]
          },
          {
            "Effect": "Allow",
            "Action": "codebuild:*",
            "Resource": "${module.ecspipeline.codebuildprojectarn}"
		      },
          {
             "Sid": "ECSPermissions"
             "Effect": "Allow",
             "Action": ["ecs:List*", "ecs:Describe*", "ecs:RegisterTaskDefinition", "ecs:Create*", "ecs:Update*", "ecs:Delete*"],
             "Resource": "*"
          },
          {
            "Action": [
                "iam:PassRole"
            ],
            "Effect": "Allow",
            "Resource": "*",
            "Condition": {
                "StringLike": {
                    "iam:PassedToService": [
                        "ecs-tasks.amazonaws.com"
                    ]
                }
            }
          },
          {
             "Sid": "CodeStarConnectionGithub"
             "Effect": "Allow",
             "Action": "codestar-connections:*",
             "Resource": "${var.codestarconn}"
          },
          {
             "Sid": "KMSActions"
             "Effect": "Allow",
             "Action": [
                "kms:Decrypt",
                "kms:GenerateDataKey"
              ],
              "Resource": "*"
          },
          {
            "Sid": "PassTaskExecRole",
            "Effect": "Allow"
            "Action": "iam:PassRole",
            "Resource": "*"
            # "Resource": "${module.ecspipeline.ecstaskexecrolearn}"          
          }
      ]
    })

    cps3bucketpolicy = jsonencode({
        "Version": "2012-10-17",
        "Statement":[
            {
                Sid : "AllowSSLRequestsOnly",
                Effect : "Deny",
                Principal : "*",
                Action : "*",
                Resource : [
                    "${module.ecspipeline.codepipelinebucketarn}",
                    "${module.ecspipeline.codepipelinebucketarn}/*"
                ],
                Condition : {
                    Bool : {
                        "aws:SecureTransport" : "false"
                    }
                }
            },
        ]
    })

  cbiampolicy = jsonencode({
	"Version": "2012-10-17",
	"Statement": [
		{
			"Effect": "Allow",
			"Action": "ecr:GetAuthorizationToken",
			"Resource": "*"
		},
		{
			"Effect": "Allow",
			"Action": [
				"ecr:BatchCheckLayerAvailability",
				"ecr:BatchGetImage",
				"ecr:CompleteLayerUpload",
				"ecr:GetDownloadUrlForLayer",
				"ecr:InitiateLayerUpload",
				"ecr:PutImage",
				"ecr:UploadLayerPart"
			],
			"Resource": "*"
		},
		{
			"Effect": "Allow",
			"Action": [
				"kms:Decrypt",
				"kms:GenerateDataKey"
			],
			"Resource": "*"
		},
		{
			"Effect": "Allow",
			"Action": "logs:*",
			"Resource": "*"
		},
    {
			"Effect": "Allow",
			"Action": ["s3:Get*","s3:List", "s3:Put*"],
			"Resource": [
        "${module.ecspipeline.codepipelinebucketarn}",
        "${module.ecspipeline.codepipelinebucketarn}/*"
      ]
		}
	]
    })

  subnets = ["subnet-0b114c6c473aa852d", "subnet-06475dd1806f5b3d5", "subnet-0b42b3d7e9a503a8c"]
  sgs = ["sg-0b2d0dbbb595d37bb"]

  ecstaskexecrolepolicy = jsonencode({
    "Version": "2012-10-17",
    "Statement": [
        {
            "Action": [
                "ecr:GetAuthorizationToken",
                "ecr:BatchCheckLayerAvailability",
                "ecr:GetDownloadUrlForLayer",
                "ecr:BatchGetImage",
                "logs:CreateLogStream",
                "logs:PutLogEvents"
            ],
            "Effect": "Allow",
            "Resource": "*"
        },
        {
            "Action": [
                "secretsmanager:GetSecretValue"
            ],
            "Effect": "Allow",
            "Resource": "*"
        },
        {
            "Action": [
                "logs:*"
            ],
            "Effect": "Allow",
            "Resource": "*"
        }
    ]
    })

ecstaskrolepolicy = jsonencode({
    "Version": "2012-10-17"
    "Statement": [
      {
        "Action": [
                "config:Get*",
                "config:Describe*",
                "config:Deliver*",
                "config:List*",
                "config:Select*"
        ]
        "Effect": "Allow",
        "Resource": "*"
      },
      {
        "Action": [
          "dynamodb:GetItem",
				  "dynamodb:PutItem"
        ]
        "Effect": "Allow",
        "Resource": "*"
      },
      {
        "Effect": "Allow",
        "Action": [
          "sts:AssumeRole"
        ],
        "Resource": [
          "arn:aws:iam::226349544664:role/g-secops-api",
          "arn:aws:iam::597570362051:role/g-secops-api",
          "arn:aws:iam::770287052800:role/g-secops-api"
        ]
      },
      {
        "Effect": "Allow",
        "Action": [
          "logs:CreateLogGroup",
          "logs:CreateLogStream",
          "logs:PutLogEvents"
        ],
        "Resource": "*"
      },
      {
            "Action": [
                "secretsmanager:GetSecretValue"
            ],
            "Effect": "Allow",
            "Resource": "*"
        },
    ]
  })
  cpu                      = 2048
  memory                   = 4096
  containerdefn    = <<TASK_DEFINITION
[
  {
    "name": "chrishostsecuritytest",
    "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
            "awslogs-group": "/ecs/chrishostsecuritytest",
            "awslogs-region": "us-west-2",
            "awslogs-stream-prefix": "ecs"
        }
    },
    "image": "226349544664.dkr.ecr.us-west-2.amazonaws.com/chris-host-security-test:latest",
    "cpu": 1024,
    "memory": 4096,
    "runtimePlatform": {
        "cpuArchitecture": "ARM64",
        "operatingSystemFamily": "LINUX"
    },
    "essential": true,
    "environment":[
      {
        "name":"GOOGLE_CLOUD_PROJECT",
        "value":"awsorgaccountinfoupload"
      },
      {
        "name":"GOOGLE_CREDENTIALS_SECRET_NAME",
        "value":"google-credentials"
      }
    ],
    "secrets": [
      {
        "name": "GOOGLE_APPLICATION_CREDENTIALS",
        "valueFrom": "arn:aws:secretsmanager:us-west-2:226349544664:secret:google-credentials-FQVati"
      }
    ],
    "readonlyRootFilesystem": false,
    "portMappings": [
      {
        "hostPort": 8080,
        "protocol": "tcp",
        "containerPort": 8080
      }
    ]
  }
]
TASK_DEFINITION

ecrlifecyclepolicy = <<EOF
{
    "rules": [
        {
            "rulePriority": 1,
            "description": "Retain 5 latest images",
            "selection": {
                "tagStatus": "tagged",
                "tagPrefixList": ["build-"],
                "countType": "imageCountMoreThan",
                "countNumber": 5
            },
            "action": {
                "type": "expire"
            }
        }
    ]
}
EOF

}
#createloggroup
resource "aws_cloudwatch_log_group" "chrishostsecuritytestloggroup" {
  name = "/ecs/chrishostsecuritytest"
  retention_in_days = 30

  tags = {
     managedby   = var.managedby
     vcs         = var.vcs
     vcsrepourl  = var.vcsrepourl
     tforg       = var.tforg
     tfworkspace = var.tfworkspace
     manager     = var.manager
  }
}
#create eventbridge rule and iam role with permissions to trigger ecs task on a schedule
resource "aws_cloudwatch_event_rule" "chrishostsecuritytestECSTaskTrigger"{
  name = "chrishostsecuritytestECSTaskTrigger"
  description = "This Eventbridge rule triggers chrishostsecuritytest ECS Task on daily schedule"
  schedule_expression = "cron(1 7 L * ? *)"

  tags = {
     managedby   = var.managedby
     vcs         = var.vcs
     vcsrepourl  = var.vcsrepourl
     tforg       = var.tforg
     tfworkspace = var.tfworkspace
     manager     = var.manager
  }
}

resource "aws_iam_role" "chrishostsecuritytestECSTaskTriggerRole"{
  name = "chrishostsecuritytestECSTaskTriggerRole"

  assume_role_policy = jsonencode({
    "Version": "2012-10-17",
    "Statement": [
      {
        "Effect": "Allow",
        "Principal": {
          "Service": "events.amazonaws.com"
        },
        "Action": "sts:AssumeRole",
        "Condition": {
          "ArnEquals":{
            "aws:SourceArn": "${aws_cloudwatch_event_rule.chrishostsecuritytestECSTaskTrigger.arn}"
          }
        }
      }
    ]
  })

  tags = {
	  ManagedBy = var.managedby 
    VCS = var.vcs 
    RepositoryURL = var.vcsrepourl 
    TerraformOrg = var.tforg 
    TerraformWorkspace = var.tfworkspace 
    Manager = var.manager 
  }
}

#IAM Policy for EventBridgeRuleInvokeECSTaskRole
resource "aws_iam_role_policy" "chrishostsecuritytestECSTaskTriggerPolicy" {
  name = "chrishostsecuritytestECSTaskTriggerPolicy"
  role = aws_iam_role.chrishostsecuritytestECSTaskTriggerRole.id
  policy = jsonencode({
       "Version": "2012-10-17",
       "Statement": [
          {
            "Action": ["ecs:RunTask","ecs:StartTask"],
            "Effect": "Allow",
            "Resource": ["arn:aws:ecs:us-west-2:226349544664:task-definition/chrishostsecuritytesttask:*"]
          },
          {
            "Action": "iam:PassRole",
            "Effect": "Allow",
            "Resource": [
              "${module.ecspipeline.ecstaskrole}",
              "${module.ecspipeline.ecstaskexecrole}"
            ]
          }
       ]
    })
}

#Target ECS Task for eventbridge rule
resource "aws_cloudwatch_event_target" "chrishostsecuritytestECSTaskTarget"{
  target_id = "chrishostsecuritytestECSTaskTarget"
  rule = aws_cloudwatch_event_rule.chrishostsecuritytestECSTaskTrigger.name
  arn = "arn:aws:ecs:us-west-2:226349544664:cluster/ECSPipelineTest-Cluster"
  role_arn = aws_iam_role.chrishostsecuritytestECSTaskTriggerRole.arn

  ecs_target {
    task_count          = 1
    task_definition_arn = "arn:aws:ecs:us-west-2:226349544664:task-definition/chrishostsecuritytesttask"
    launch_type = "FARGATE"
    platform_version = "LATEST"
    
    network_configuration {
      subnets          = ["subnet-0b114c6c473aa852d", "subnet-06475dd1806f5b3d5", "subnet-0b42b3d7e9a503a8c"]
      security_groups  = ["sg-0b2d0dbbb595d37bb"]
      assign_public_ip = false
   }
  }
}
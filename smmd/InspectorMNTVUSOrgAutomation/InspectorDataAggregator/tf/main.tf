resource "aws_dynamodb_table" "InspectorDataAggregator" {
    name             = "inspectordataaggregator"
    hash_key         = "PK"
    range_key        = "SK"
    billing_mode     = "PAY_PER_REQUEST"
    stream_enabled   = true
    stream_view_type = "NEW_AND_OLD_IMAGES"
    #deletion_protection_enabled = true
    
    point_in_time_recovery {
        enabled = true
    }

    attribute {
        name = "PK"
        type = "S"
    }

    attribute {
        name = "SK"
        type = "S"
    }

    ttl {
        attribute_name = "TTL"
        enabled        = true
    }

    tags = {
        managedby   = var.managedby
        vcs         = var.vcs
        vcsrepourl  = var.vcsrepourl
        tforg       = var.tforg
        tfworkspace = var.tfworkspace
        manager     = var.manager
    }
}

#ECS Task Execution Role
resource "aws_iam_role" "ECSTaskExecRole" {
  name = "${var.projectname}-ECStaskExecRole"
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Sid    = "1"
        Principal = {
          Service = "ecs-tasks.amazonaws.com"
        }
      },
    ]
  })

	inline_policy {
    name = "${var.projectname}-ECStaskExecPolicy"
    policy = jsonencode({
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
  }

  tags = {
	ManagedBy = var.managedby #"Terraform Cloud"
    VCS = var.vcs #"github.com"
    RepositoryURL = var.vcsrepourl #"https://github.com/abanerjee-svmk/containers101.git"
    TerraformOrg = var.tforg #"surveymonkey-global-it"
    TerraformWorkspace = var.tfworkspace #"containers101"
    Manager = var.manager #"abanerjee"
  }
}


#create ecs task role
resource "aws_iam_role" "ECSFargatePipelineECSTaskRole" {
  name = "${var.projectname}-ECStaskRole"
  assume_role_policy = jsonencode({
    "Version":"2012-10-17",
    "Statement":[
        {
          "Effect":"Allow",
          "Principal":{
              "Service":[
                "ecs-tasks.amazonaws.com"
              ]
          },
          "Action":"sts:AssumeRole",
          "Condition":{
              "ArnLike":{
              "aws:SourceArn":"arn:aws:ecs:us-west-2:${var.awsaccountnum}:*"
              },
              "StringEquals":{
                "aws:SourceAccount":"${var.awsaccountnum}"
              }
          }
        }
    ]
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

#create ecs task role policy
resource "aws_iam_policy" "ECSFargatePipelineECSTaskRolePolicy" {
  name        = "${var.projectname}-ECStaskRolePolicy"
  path        = "/"
  description = "${var.projectname} ECS task Role Policy"

  policy = jsonencode({
    "Version": "2012-10-17"
    "Statement": [
      {
        "Action": [
          "dynamodb:GetItem",
		  "dynamodb:PutItem"
        ]
        "Effect": "Allow",
        "Resource": "arn:aws:dynamodb:us-west-2:226349544664:table/inspectordataaggregator"
      },
      {
        "Effect": "Allow",
        "Action": [
          "sts:AssumeRole"
        ],
        "Resource": [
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
      }
    ]
  })
}

#create role policy attachment for ecs task role
resource "aws_iam_role_policy_attachment" "ECSFargatePipelineECSTaskRolePolicyAttachment" {
  role       = aws_iam_role.ECSFargatePipelineECSTaskRole.name
  policy_arn = aws_iam_policy.ECSFargatePipelineECSTaskRolePolicy.arn
}

#createloggroup
resource "aws_cloudwatch_log_group" "inspectordataaggregatorloggroup" {
  name = "/ecs/inspectordataaggregator"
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

#create an initial task defn
resource "aws_ecs_task_definition" "inspectordataaggregatortaskdefn" {
  family                   = "inspectordataaggregatortask"
  execution_role_arn = aws_iam_role.ECSTaskExecRole.arn
  task_role_arn = aws_iam_role.ECSFargatePipelineECSTaskRole.arn
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = 4096
  memory                   = 24576
  container_definitions    = <<TASK_DEFINITION
[
  {
    "name": "inspectordataaggregator",
    "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
            "awslogs-group": "/ecs/inspectordataaggregator",
            "awslogs-region": "us-west-2",
            "awslogs-stream-prefix": "ecs"
        }
    },
    "image": "226349544664.dkr.ecr.us-west-2.amazonaws.com/inspector-data-aggregator:build-db1b8348-35da-4069-8c9d-2ec79119e8cf",
    "essential": true,
    "readonlyRootFilesystem": true,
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
}

#ECS Service
resource "aws_ecs_service" "ecsinspectordataaggregatorservice" {
  name            = "${var.projectname}-Service"
  cluster         = var.ecsclustername 
  task_definition = aws_ecs_task_definition.inspectordataaggregatortaskdefn.arn 
  desired_count   = 0

  lifecycle {
    ignore_changes = [ task_definition, load_balancer ] 
    #ignore_changes = [ load_balancer ] 
  }

  launch_type = "FARGATE"

  deployment_controller {
    type = "ECS"
  }

  network_configuration {
    subnets         = ["subnet-0b114c6c473aa852d", "subnet-06475dd1806f5b3d5", "subnet-0b42b3d7e9a503a8c"]
    security_groups = ["sg-0b2d0dbbb595d37bb"]
  }

 tags = {
     managedby   = var.managedby
     vcs         = var.vcs
     vcsrepourl  = var.vcsrepourl
     tforg       = var.tforg
     tfworkspace = var.tfworkspace
     manager     = var.manager
  }
}

#create ecs pipeline with tf module v 0.2.9 that incorporates container vuln checks and approval
module "ecspipeline"{
  source  = "app.terraform.io/surveymonkey-global-it/ecsfargate-pipeline/aws"
  version = "0.2.9"
  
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
  codestarconnectionarn = var.codestarconnectionarn 
  reponame = var.reponame
  repobranch = var.repobranch
  ecsclustername = var.ecsclustername 
  ecsservicename = aws_ecs_service.ecsinspectordataaggregatorservice.name
  privmode = true
  computetype = var.computetype
  image = var.image
  envtype = var.envtype
  imgcreds = var.imgcreds
  buildapprovalsnstopic = var.buildapprovalsnstopic
  customdata = "IMAGE_DETAILS=#{InspectorDataAggregator-CodeBuildProject.IMAGE_URI}|#{InspectorDataAggregator-CodeBuildProject.IMAGE_DIGEST}"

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
             "Resource": "${var.codestarconnectionarn}"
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
            "Resource": "${aws_iam_role.ECSTaskExecRole.arn}"
          },
          {
            "Sid": "PublishMessageToContainerApprovalTopic",
            "Effect": "Allow"
            "Action": "sns:Publish",
            "Resource": "${var.buildapprovalsnstopic}"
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
				"ecr:UploadLayerPart",
        "ecr:DescribeImages"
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
}

#add ecr repository lifecycle policy
resource "aws_ecr_lifecycle_policy" "ecrretain5latestimages" {
  repository = var.ecrreponame

  policy = <<EOF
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

#create eventbridge rule and iam role with permissions to trigger ecs task on a schedule
resource "aws_cloudwatch_event_rule" "DailyInspectorDataAggregatorECSTaskTrigger"{
  name = "DailyInspectorDataAggregatorECSTaskTrigger"
  description = "This Eventbridge rule triggers InspectorDataAggregator ECS Task on daily schedule"
  schedule_expression = "cron(30 7 * * ? *)"

  tags = {
     managedby   = var.managedby
     vcs         = var.vcs
     vcsrepourl  = var.vcsrepourl
     tforg       = var.tforg
     tfworkspace = var.tfworkspace
     manager     = var.manager
  }
}

resource "aws_iam_role" "EventBridgeRuleInvokeInspectorDataAggECSTaskRole"{
  name = "EventBridgeRuleInvokeInspectorDataAggECSTaskRole"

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
            "aws:SourceArn": "${aws_cloudwatch_event_rule.DailyInspectorDataAggregatorECSTaskTrigger.arn}"
          }
        }
      }
    ]
  })

  inline_policy {
    name = "EventBridgeInvokeInspectorDataAggECSTaskPolicy"

    policy = jsonencode({
       "Version": "2012-10-17",
       "Statement": [
          {
            "Action": ["ecs:RunTask","ecs:StartTask"],
            "Effect": "Allow",
            "Resource": ["arn:aws:ecs:us-west-2:226349544664:task-definition/inspectordataaggregatortask:*"]
          },
          {
            "Action": "iam:PassRole",
            "Effect": "Allow",
            "Resource": [
              "${aws_iam_role.ECSFargatePipelineECSTaskRole.arn}",
              "${aws_iam_role.ECSTaskExecRole.arn}"
            ]
          }
       ]
    })
  }
}

#Target ECS Task for eventbridge rule
resource "aws_cloudwatch_event_target" "EventBridgeRuleInspectorDataAggECSTaskTarget"{
  target_id = "EventBridgeRuleInspectorDataAggECSTaskTarget"
  rule = aws_cloudwatch_event_rule.DailyInspectorDataAggregatorECSTaskTrigger.name
  arn = "arn:aws:ecs:us-west-2:226349544664:cluster/ECSPipelineTest-Cluster"
  role_arn = aws_iam_role.EventBridgeRuleInvokeInspectorDataAggECSTaskRole.arn

  ecs_target {
    task_count          = 1
    task_definition_arn = "arn:aws:ecs:us-west-2:226349544664:task-definition/inspectordataaggregatortask"
    launch_type = "FARGATE"
    
    network_configuration {
      subnets         = ["subnet-0b114c6c473aa852d"]
      security_groups = ["sg-0b2d0dbbb595d37bb"]
   }
  }
}

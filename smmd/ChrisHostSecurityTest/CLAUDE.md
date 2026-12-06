# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a security monitoring tool that runs as an ECS Fargate task on AWS. It aggregates security tool coverage across the organization by querying multiple security platforms (Crowdstrike, Zscaler, CyberHaven) and asset management (Oomnitza), then reports compliance gaps to a Google Sheet.

The application is written in Go and deployed via AWS CodePipeline with automated builds targeting ARM64 architecture.

## Build and Deployment

### Local Development
- Build locally: `GOARCH=arm64 GOOS=linux go build -o ./main`
- Install dependencies: `go mod download`
- The application is compiled for ARM64/Linux to match the Fargate runtime

### CI/CD Pipeline
- Automated via AWS CodePipeline triggered by GitHub commits
- Build process defined in `buildspec.yml`:
  - Builds ARM64 Docker image
  - Pushes to ECR: `226349544664.dkr.ecr.us-west-2.amazonaws.com/chris-host-security-test`
  - Tags images as `build-<CODEBUILD_BUILD_ID>`
  - Generates `imagedefinitions.json` for ECS deployment
- Infrastructure managed by Terraform in `tf/` directory

### Terraform Infrastructure
- Uses custom Terraform module: `app.terraform.io/surveymonkey-global-it/ecsfargate-pipeline/aws`
- Creates: ECR repository, CodePipeline, CodeBuild project, ECS task definition, EventBridge scheduled trigger
- ECS task runs monthly on last day of month at 7:01 AM UTC: `cron(1 7 L * ? *)`
- Task definition family: `chrishostsecuritytesttask`
- Cluster: `ECSPipelineTest-Cluster`
- Network: Runs in private subnets with no public IP
- IAM policies grant access to: AWS Config, Secrets Manager, STS (role assumption), DynamoDB

## Application Architecture

### Core Functionality
The application performs security tool coverage analysis across multiple dimensions:

1. **Corporate Devices**: Queries Oomnitza for deployed laptops/workstations, then checks which have Crowdstrike, Zscaler, and CyberHaven agents installed
2. **SM Apply EC2**: Queries AWS Config for running EC2 instances in account 952640041478, validates Crowdstrike coverage
3. **Usabilla EC2**: Queries AWS Config for running instances across Usabilla accounts (546972026364, 483369926617, 576964557838, 644152709166, 344894627543), checks Crowdstrike coverage and detects RFM (Reduced Functionality Mode)
4. **US/EU Org EC2**: Queries AWS Config aggregators in US (us-west-2) and EU (eu-west-1) orgs, validates Crowdstrike coverage
5. **Agent Version Distribution**: Tracks agent version distribution across all security tools for compliance monitoring

### Data Flow
1. Retrieves credentials from AWS Secrets Manager (Oomnitza, Crowdstrike tenants, Zscaler, CyberHaven, Google Cloud)
2. Queries each security platform API for device/endpoint data
3. Cross-references devices by hostname or serial number to identify coverage gaps
4. Queries AWS Config aggregators for EC2 inventory
5. Writes results to Google Sheets (separate sheets per month per tool: `MMM-YYYY-CRWD`, `MMM-YYYY-ZS`, `MMM-YYYY-CH`)

### Key External Integrations
- **Oomnitza API**: Asset management system (base URL: `https://surveymonkey.oomnitza.com/api/v3/assets`)
- **Crowdstrike**: Two tenants via gofalcon SDK (Momentive tenant for corp/Azure/SMApply/Wufoo, MomentiveAi tenant for Usabilla)
- **Zscaler**: Client connector API (`https://api-mobile.zscalerthree.net`)
- **CyberHaven**: Public API v2 (`https://surveymonkey.cyberhaven.io/public/v2`)
- **AWS Config**: Aggregators in security accounts (226349544664, 597570362051/US audit, 770287052800/EU audit)
- **Google Sheets API**: Writes to spreadsheet ID `10MN6aWSAy2xG7C6ZnI4B45u66aYIZ5EMCsdgBnXRJCE`

### AWS Role Assumptions
The task role assumes roles in audit accounts to query AWS Config:
- US Org: `arn:aws:iam::597570362051:role/g-secops-api`
- EU Org: `arn:aws:iam::770287052800:role/g-secops-api`

## Important Notes

### Secrets Management
All API credentials stored in AWS Secrets Manager (us-west-2):
- `OomnitzaApiToken`
- `CrwdAutomationCredsMntvTenant` (Corporate/Azure Crowdstrike tenant)
- `CrwdAutomationCredsMntvAiTenant` (Usabilla Crowdstrike tenant)
- `ZscalerAPIToken`
- `CyberHavenApiKeyV2`
- `google-credentials` (Workload Identity Federation JSON)

### Data Matching Logic
- Corporate devices: Match by device name (hostname)
- Zscaler: Hostnames stored in lowercase, requires case-insensitive matching
- EC2 instances: SM Apply uses `.smapply.tech` FQDN suffix; Usabilla/Org uses EC2 instance ID
- Crowdstrike: Can match by hostname OR instance ID depending on context (controlled by `instanceid` boolean parameter in `crwdGetHostData`)

### Performance Considerations
- Crowdstrike API batches device details requests (100 AIDs per call)
- Zscaler pagination: 5000 devices per page
- Oomnitza pagination: 200 assets per page
- CyberHaven: Single request with 5000 page size
- AWS Config: Handles pagination automatically via NextToken

### Compliance Filters
Oomnitza filter for active corporate devices:
```
(assigned_to isnt NULL) and (status eq 'Deployed') and (assigned_user_status eq 'True') and (to_be_collected_1 eq '0') and (last_check_in_date in THISMONTH())
```

Crowdstrike filter examples:
- Corporate workstations: `groups:'1e75f70cdab2463dbed8f9d84c1a1e2c'`
- SM Apply: `service_provider_account_id:'952640041478'`
- Usabilla last 24h: `(service_provider_account_id:'546972026364',...)+(last_seen:>='now-24h'+last_seen:<'now')`

### Output Structure
Google Sheets per tool contain:
- Total device count and non-compliance percentage
- List of non-compliant devices (by hostname/serial/instance ID)
- Agent version distribution (version → count)
- Separate sections for different device categories (corp, SM Apply, Usabilla, US Org, EU Org)

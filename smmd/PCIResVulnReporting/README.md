# PCIResVulnReporting
PCI environment at Surveymonkey comprises of workloads in the following accounts

* 273354643469 - mntv-us-cde-prod-01
* 396913698580 - mntv-eu-cde-prod-01

This lambda function retrieves data from Logscale SIEM to analyze which ECR images were pulled to launch containerized workloads on ECS Fargate within a time period in CDE US and EU.
It analyzes vulnerabilities that meet the severity and threshold for those ECR images using data from Security Hub ingested from Inspector and writes the relevant data to a google sheet.

To begin the remediation process Jira will be cut by the security team as and when deemed necessary. 
Jira Tracker for 2025 PCI reporting and remediation: https://surveymonkey.atlassian.net/browse/SEC-8016

# Yearly Task
2025 File: https://docs.google.com/spreadsheets/d/15uZV_LgRDls8OfKidQeXJMGdFGWUQmjSH3yw7z7yLhg/edit?gid=163597362#gid=163597362
2026 Make a copy of the above file
Make sure it is shared with the same personnel with same access grants
Copy the file id of the new file from the url for eg: file id for the above file url is "15uZV_LgRDls8OfKidQeXJMGdFGWUQmjSH3yw7z7yLhg"
Replace line number 145 in December with the new file id - fileID := "15uZV_LgRDls8OfKidQeXJMGdFGWUQmjSH3yw7z7yLhg" //PCI Vulnerability Management and Reporting 2025 google sheet

# Architecture Diagram
![alt text](https://github.com/mntv-secops/PCIResVulnReporting/blob/main/PCIVulnReporting.png)

Hybrid: ECS/EKS + ECR filtering

# Deployed Images

// 1. List all ECS task definitions in PCI accounts (273354643469, 396913698580)
// 2. Extract image ARNs from task definitions where family contains "pci"
// 3. Get running tasks to confirm active usage
// 4. Query Security Hub for findings on those specific image ARNs

# 1. List all ECS task definitions with "pci" in family name (US account)
aws ecs list-task-definitions \
  --family-prefix pci \
  --region us-west-2 \
  --profile <us-pci-profile>

# 2. Describe specific task definition to extract image ARNs
aws ecs describe-task-definition \
  --task-definition <task-def-arn-from-step-1> \
  --region us-west-2 \
  --profile <us-pci-profile> \
  --query 'taskDefinition.containerDefinitions[*].image' \
  --output text

# 3. List all ECS clusters in the account
aws ecs list-clusters \
  --region us-west-2 \
  --profile <us-pci-profile>

# 4. List services in each cluster
aws ecs list-services \
  --cluster <cluster-name> \
  --region us-west-2 \
  --profile <us-pci-profile>

# 5. Get running tasks for a service
aws ecs list-tasks \
  --cluster <cluster-name> \
  --service-name <service-name> \
  --desired-status RUNNING \
  --region us-west-2 \
  --profile <us-pci-profile>

# 6. Describe running tasks to see which task definition they're using
aws ecs describe-tasks \
  --cluster <cluster-name> \
  --tasks <task-id-from-step-5> \
  --region us-west-2 \
  --profile <us-pci-profile> \
  --query 'tasks[*].[taskDefinitionArn,lastStatus,containers[*].image]' \
  --output table

# --- ONE-LINER: Get all active PCI images from running tasks ---
for cluster in $(aws ecs list-clusters --region us-west-2 --query 'clusterArns[*]' --output text); do
  for service in $(aws ecs list-services --cluster $cluster --region us-west-2 --query 'serviceArns[*]' --output text); do
    aws ecs describe-services --cluster $cluster --services $service --region us-west-2 \
      --query 'services[?contains(serviceName, `pci`)].taskDefinition' --output text | \
    while read taskdef; do
      aws ecs describe-task-definition --task-definition $taskdef --region us-west-2 \
        --query 'taskDefinition.containerDefinitions[*].image' --output text
    done
  done
done | sort -u

# --- EU Account (repeat with different region/profile) ---
for cluster in $(aws ecs list-clusters --region eu-west-1 --query 'clusterArns[*]' --output text); do
  for service in $(aws ecs list-services --cluster $cluster --region eu-west-1 --query 'serviceArns[*]' --output text); do
    aws ecs describe-services --cluster $cluster --services $service --region eu-west-1 \
      --query 'services[?contains(serviceName, `pci`)].taskDefinition' --output text | \
    while read taskdef; do
      aws ecs describe-task-definition --task-definition $taskdef --region eu-west-1 \
        --query 'taskDefinition.containerDefinitions[*].image' --output text
    done
  done
done | sort -u

# --- Get images from ALL running tasks (not just PCI-named services) with "pci" in image ---
for cluster in $(aws ecs list-clusters --region us-west-2 --query 'clusterArns[*]' --output text); do
  for task in $(aws ecs list-tasks --cluster $cluster --desired-status RUNNING --region us-west-2 --query 'taskArns[*]' --output text); do
    aws ecs describe-tasks --cluster $cluster --tasks $task --region us-west-2 \
      --query 'tasks[*].containers[*].image' --output text
  done
done | grep -i pci | sort -u


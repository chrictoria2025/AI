# SVMKCyberHavenIncMgr
Lambda retrieves Cyberhaven incidents on a schedule and manages incident processing

Eventbridge rule triggers this lambda function every 15 mins per current schedule.
Lambda authenticates to Cyberhaven API and retrieves all the incidents from currenttime and 15 minutes prior 
Creates a Jira in CH Jira project.

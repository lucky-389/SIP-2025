SIP - 2025 (Automation of Cobrwose Service for Setting up New Partner and Update License for Existing Partner)

Contains just some clarifications regarding the project deployment.

- fontend folder was just for project purpose, so we don't need to deploy it.

- ohter files section contains three files run.sh - contains just some commands to run the project on local (no need), Jenkinsfile - contains the groovy script of Jenkins pipeline, minikube-kubeconfig - imported as secret file in Jenkins.

- - Following are the fields in the collections of MongoDB which we are using in this project.

- collection name: configs
gitlabAccessToken: "glpat-Ymh5f5sZcPty_Z6KMXeX"
gitlabProjectId: "70209414"
gitlabBranchName: "main"
gitlabBaseUrl: "https://gitlab.com/api/v4"
helmChartPath: "test-helm-charts"
k8sClusterNamespace: "default"
gitlabFilePath: "releases"

- collection name: mongourls
url: "mongodb://old-url"
version: 1

- collection name: reidsurls (indexed on version)
url: "redis://old-redis"
version: 1
lastDbNoUsed: 5

- collection name: logs
jobId: "114"
status: "2025/06/30 11:41:46 main.go:18: cobrowse-setup-for-partner eyJhbGciOiJ…"
error: ""
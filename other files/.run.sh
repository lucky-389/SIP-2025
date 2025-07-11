
docker run -d \
  --name jenkins \
  -p 8080:8080 \
  -p 50000:50000 \
  -v jenkins_home:/var/jenkins_home \
  --add-host minikube:192.168.49.2 \
  -v $(pwd)/minikube-embedded.yaml:/var/jenkins_home/.kube/config:ro \
  -v /var/run/docker.sock:/var/run/docker.sock \
  --group-add 101 \
  -e JAVA_OPTS="-Dhudson.model.DirectoryBrowserSupport.CSP=\"\"" \
  jenkins-agent-k8s

# give permission to run scripts (for frontend)
System.setProperty("hudson.model.DirectoryBrowserSupport.CSP", "")

# stop and remove the container
docker stop jenkins && docker rm jenkins

# build the image
docker build -t jenkins-agent-k8s:latest -f Dockerfile-agent .

# proxy to minikube
kubectl proxy --address=0.0.0.0 --port=8001 --accept-hosts='.*'

base64 -i /Users/girvar.patidar/.minikube/ca.crt | tr -d '\n'
base64 -i /Users/girvar.patidar/.minikube/profiles/minikube/client.crt | tr -d '\n'
base64 -i /Users/girvar.patidar/.minikube/profiles/minikube/client.key | tr -d '\n'

minikube service qa6-app1-simpleapp-svc --url

license key: y8rcgM99l_fACA

cobrowse helm repo: https://github.com/cobrowseio/cobrowse-sdk-ios-binary.git

gitlab PAT: glpat-Ymh5f5sZcPty_Z6KMXeX
github PAT: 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
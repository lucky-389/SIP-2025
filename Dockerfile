FROM jenkins/jenkins:lts

# Switch to root to install additional packages
USER root

# Install curl (if it’s not already present) and Docker CLI (so minikube can talk to Docker)
RUN apt-get update && \
    apt-get install -y --no-install-recommends \
      curl \
      docker.io \
    && rm -rf /var/lib/apt/lists/*

# Install kubectl
RUN curl -LO "https://dl.k8s.io/release/$(curl -L -s https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl" \
 && install -o root -g root -m 0755 kubectl /usr/local/bin/kubectl \
 && rm kubectl

# Install minikube
RUN curl -Lo minikube https://storage.googleapis.com/minikube/releases/latest/minikube-linux-amd64 \
 && install -o root -g root -m 0755 minikube /usr/local/bin/minikube \
 && rm minikube

# (Optional) Give jenkins user access to Docker
RUN usermod -aG docker jenkins

# Switch back to the jenkins user
USER jenkins

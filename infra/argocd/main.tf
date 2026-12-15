resource "helm_release" "argocd" {
  name             = "argocd"
  repository       = "https://argoproj.github.io/argo-helm"
  chart            = "argo-cd"
  version          = "10.20.12"
  namespace        = "argocd"
  create_namespace = true
  timeout          = 900

  values = [yamlencode({
    configs = {
      secret = {
        # bcrypt of "admin".
        argocdServerAdminPassword      = "$2a$10$jlBujGN5fv497.w2o.83muz1jktAzMPXa7X.Zg2lylw1lvguachYu"
        argocdServerAdminPasswordMtime = "2026-12-15T00:00:00Z"
      }
    }
    server = {
      # Must match the port mapping in infra/kind/kind.yaml.
      service = { type = "NodePort", nodePortHttps = 30443 }
    }
  })]
}

resource "helm_release" "external_secrets" {
  name             = "external-secrets"
  repository       = "https://charts.external-secrets.io"
  chart            = "external-secrets"
  version          = "2.15.0"
  namespace        = "external-secrets"
  create_namespace = true

  values = [yamlencode({
    extraEnv = [
      { name = "AWS_SECRETSMANAGER_ENDPOINT", value = "http://ministack:4566" },
      { name = "AWS_ACCESS_KEY_ID", value = "test" },
      { name = "AWS_SECRET_ACCESS_KEY", value = "test" },
    ]
  })]
}

resource "helm_release" "root" {
  name       = "root"
  repository = "https://argoproj.github.io/argo-helm"
  chart      = "argocd-apps"
  version    = "2.0.10"
  namespace  = "argocd"
  depends_on = [helm_release.argocd, helm_release.external_secrets]

  values = [yamlencode({
    applications = {
      root = {
        namespace = "argocd"
        project   = "default"
        source = {
          repoURL        = "https://github.com/dajimenezriv/learnings-deploy"
          targetRevision = "main"
          path           = "argocd/apps"
        }
        destination = {
          server    = "https://kubernetes.default.svc"
          namespace = "argocd"
        }
        syncPolicy = {
          automated = { prune = true, selfHeal = true }
        }
      }
    }
  })]
}

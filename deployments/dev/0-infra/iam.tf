# Description: This file is responsible for creating the service account and assigning the roles to the service account.
resource "google_project_service" "apis" {
  for_each = toset(var.apis)
  project  = var.project_id
  service  = each.key
}

# Github Actions Service Account
resource "google_service_account" "github_actions_sa" {
  account_id                   = "github-actions-sa"
  display_name                 = "Github Actions Service Account"
  project                      = var.project_id
  create_ignore_already_exists = true
}

resource "google_project_iam_member" "github_actions_iam" {
  for_each = toset([
    "roles/iam.workloadIdentityUser",
    "roles/storage.admin",
    "roles/run.admin",
    "roles/logging.logWriter",
    "roles/logging.configWriter", # manage log buckets, sinks, and linked datasets
    "roles/bigquery.dataEditor",  # create/update BigQuery datasets and view tables
    "roles/bigquery.jobUser",     # run BigQuery jobs (required alongside dataEditor)
    "roles/iam.serviceAccountUser",
    "roles/iam.serviceAccountTokenCreator",
    "roles/artifactregistry.admin",
    "roles/secretmanager.secretAccessor",
    "roles/aiplatform.user",
    # Roles for Terraform to plan and apply
    "roles/serviceusage.serviceUsageAdmin",
    "roles/resourcemanager.projectIamAdmin",
    "roles/iam.serviceAccountAdmin",
    "roles/iam.workloadIdentityPoolAdmin",
    "roles/secretmanager.viewer"
  ])
  project = var.project_id
  role    = each.key
  member  = "serviceAccount:${google_service_account.github_actions_sa.email}"
}

resource "google_secret_manager_secret_iam_member" "github_actions_sa_secret_access" {
  for_each = local.secret_ids
  project  = data.google_project.project.number
  # Extract the short secret_id from the full resource id
  secret_id = each.value
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.github_actions_sa.email}"
}

# Read-only service account for plan-only runs of PR-authored OpenTofu code.
# It can read the project, its IAM policies and the state bucket, but it has no
# write role, so a dev preview can only ever produce a plan.
resource "google_service_account" "github_actions_plan_sa" {
  account_id                   = "github-actions-plan-sa"
  display_name                 = "Github Actions Plan (read-only) Service Account"
  project                      = var.project_id
  create_ignore_already_exists = true
}

resource "google_project_iam_member" "github_actions_plan_iam" {
  for_each = toset([
    "roles/viewer",                  # refresh every resource the layers manage
    "roles/iam.securityReviewer",    # read the IAM policies the layers reconcile
    "roles/artifactregistry.reader", # read the image data sources in 1-services
  ])
  project = var.project_id
  role    = each.key
  member  = "serviceAccount:${google_service_account.github_actions_plan_sa.email}"
}

# Only the DB password secrets that a plan has to read, never the whole project.
resource "google_secret_manager_secret_iam_member" "github_actions_plan_secret_access" {
  for_each  = local.secret_ids
  project   = data.google_project.project.number
  secret_id = each.value
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.github_actions_plan_sa.email}"
}

# The GCS backend is read without locking in plan-only runs, so reading the
# state object is all the plan account needs. The bucket name mirrors the
# backend block in providers.tf.
resource "google_storage_bucket_iam_member" "github_actions_plan_state_reader" {
  bucket = "swim-gen-state-dev"
  role   = "roles/storage.objectViewer"
  member = "serviceAccount:${google_service_account.github_actions_plan_sa.email}"
}

# Backend Service Account
resource "google_service_account" "swim_gen_backend_sa" {
  account_id                   = "swim-gen-backend-sa"
  display_name                 = "Swim Gen Backend Service Account"
  project                      = var.project_id
  create_ignore_already_exists = true
}

resource "google_project_iam_member" "swim_gen_backend_iam" {
  for_each = toset([
    "roles/secretmanager.secretAccessor",
    "roles/storage.admin",
    "roles/aiplatform.user",
    "roles/iam.serviceAccountTokenCreator",
    "roles/monitoring.metricWriter",
    "roles/cloudtrace.agent",
  ])
  project = var.project_id
  role    = each.key
  member  = "serviceAccount:${google_service_account.swim_gen_backend_sa.email}"
}

resource "google_secret_manager_secret_iam_member" "swim_gen_backend_sa_secret_access" {
  for_each  = local.secret_ids
  secret_id = each.value
  project   = data.google_project.project.number
  role      = "roles/secretmanager.secretAccessor"
  member    = "serviceAccount:${google_service_account.swim_gen_backend_sa.email}"
}

# Frontend Service Account
resource "google_service_account" "swim_gen_frontend_sa" {
  account_id                   = "swim-gen-frontend-sa"
  display_name                 = "Swim Gen Frontend Service Account"
  project                      = var.project_id
  create_ignore_already_exists = true
}

resource "google_service_account_iam_member" "swim_gen_frontend_token_creator_self" {
  service_account_id = google_service_account.swim_gen_frontend_sa.name
  role               = "roles/iam.serviceAccountTokenCreator"
  member             = "serviceAccount:${google_service_account.swim_gen_frontend_sa.email}"
}

resource "google_project_iam_member" "swim_gen_frontend_iam" {
  for_each = toset([
    "roles/monitoring.metricWriter",
    "roles/cloudtrace.agent",
  ])
  project = var.project_id
  role    = each.key
  member  = "serviceAccount:${google_service_account.swim_gen_frontend_sa.email}"
}

# Make the Github Actions service account a user of the Cloud Run service accounts
resource "google_service_account_iam_member" "github_actions_sa_user_backend" {
  service_account_id = google_service_account.swim_gen_backend_sa.name
  role               = "roles/iam.serviceAccountUser"
  member             = "serviceAccount:${google_service_account.github_actions_sa.email}"
}

resource "google_service_account_iam_member" "github_actions_sa_user_frontend" {
  service_account_id = google_service_account.swim_gen_frontend_sa.name
  role               = "roles/iam.serviceAccountUser"
  member             = "serviceAccount:${google_service_account.github_actions_sa.email}"
}

# Sign PDF Service Account
resource "google_service_account" "pdf_export_sa" {
  account_id                   = "pdf-export-sa"
  display_name                 = "Sign PDF Service Account"
  project                      = var.project_id
  create_ignore_already_exists = true
}


# Allow the Backend service account to impersonate the PDF export service account
resource "google_service_account_iam_member" "pdf_export_sa_user" {
  service_account_id = google_service_account.pdf_export_sa.name
  role               = "roles/iam.serviceAccountUser"
  member             = "serviceAccount:${google_service_account.swim_gen_backend_sa.email}"
}

# Give the PDF export service account access to the storage bucket
resource "google_storage_bucket_iam_member" "pdf_export_sa_access" {
  for_each = toset([
    "roles/storage.objectAdmin",
    "roles/storage.objectViewer",
  ])
  bucket = google_storage_bucket.exported_pdfs.name
  role   = each.key
  member = "serviceAccount:${google_service_account.pdf_export_sa.email}"
}

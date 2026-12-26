# Deployment Instructions

## GitHub Secrets Required

The following secrets must be configured in your GitHub repository settings:

- `VPS_HOST`: IP address or hostname of your VPS
- `VPS_USER`: SSH username for accessing the VPS
- `VPS_SSH_KEY`: Private SSH key for authenticating with the VPS

## Setup Steps

1. Configure the above secrets in your GitHub repository:
   - Go to Settings → Secrets and variables → Actions
   - Add each secret with its corresponding value

2. Ensure your VPS has Docker installed and configured properly

3. Update your docker-compose.yml file (if needed) to match your deployment environment

4. Push changes to the `main` branch to trigger the deployment workflow

## Notes

- The workflow will automatically build and push images to GitHub Container Registry
- The deploy job will SSH into your VPS and pull the latest images from GHCR
- Make sure the VPS user has appropriate permissions for Docker operations
# Repository Separation Plan

## Overview
Split GoDeploy into two repositories:
1. **godeploy** (OSS) - Self-hosted Docker/Nginx packaging
2. **godeploy-cli** (SaaS) - Cloud deployment client for godeploy.app

## File Distribution

### godeploy (OSS Repository)
Keep these files/packages:
```
cmd/godeploy/
  - main.go
  - godeploy.go (remove deploy, auth commands)
  
internal/
  - config/      # Shared config structure
  - nginx/       # Nginx generation
  - docker/      # Docker generation
  - archive/     # Archive utilities
  - version/     # Version management

Features:
- init (create config)
- package (generate Docker/Nginx)
- serve (local testing)
- version
```

### godeploy-cli (SaaS Repository)
Move/copy these files:
```
cmd/godeploy-cli/
  - main.go
  - cli.go (auth, deploy, status commands)
  
internal/
  - api/         # API client
  - auth/        # Authentication
  - config/      # Shared config (copied)
  - archive/     # Archive utilities (copied)
  - version/     # Version management (copied)

Features:
- auth login/signup/logout/status
- deploy
- projects (list, status)
- version
```

## Shared Code Strategy

### Option 1: Duplicate Common Code
- Copy `config`, `archive`, `version` packages
- Pros: Independent repos, no dependencies
- Cons: Code duplication, maintenance overhead

### Option 2: Shared Library
- Create `godeploy-core` library
- Both repos import shared functionality
- Pros: Single source of truth
- Cons: Additional dependency

### Option 3: Git Submodules
- Use submodules for shared code
- Pros: Shared code, version control
- Cons: Complex git workflow

## Recommended Approach

1. **Phase 1**: Duplicate common code (Option 1)
   - Fast separation
   - Independent development
   - Can refactor later

2. **Phase 2**: Evaluate shared library if needed
   - After both repos stabilize
   - If maintenance becomes issue

## Implementation Steps

### Step 1: Prepare godeploy-cli
1. Copy project structure
2. Copy auth and API packages
3. Copy shared utilities (config, archive)
4. Create new main.go with only SaaS commands
5. Update go.mod for godeploy-cli
6. Add README focused on cloud deployment

### Step 2: Clean up godeploy (OSS)
1. Remove auth package
2. Remove api package  
3. Remove deploy command
4. Remove auth commands
5. Update README to focus on self-hosting
6. Update installation instructions

### Step 3: Update Documentation
1. godeploy README: Focus on Docker/self-hosting
2. godeploy-cli README: Focus on cloud deployment
3. Create migration guide for existing users

### Step 4: CI/CD Setup
1. GitHub Actions for both repos
2. Separate release workflows
3. Different binary names (godeploy vs godeploy-cli)

## Binary Names
- **godeploy**: OSS self-hosting tool
- **godeploy-cli** or **gdcli**: SaaS cloud deployment

## Configuration Compatibility
Both tools use same `godeploy.config.json` format for easy migration between self-hosted and cloud.

## Next Actions
1. Set up godeploy-cli repository structure
2. Copy necessary files
3. Refactor to remove unnecessary code
4. Test both tools independently
5. Update documentation
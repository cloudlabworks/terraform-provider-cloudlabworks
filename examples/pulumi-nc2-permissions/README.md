# NC2 permissions with Pulumi YAML

This example wraps the same CloudLab Works Terraform provider using the Pulumi Terraform bridge. It reads publicly documented requirements; it creates no cloud resources and needs no cloud credentials.

**Availability:** The YAML lookup has been verified with a locally packaged CloudLab Works provider. Run the registry-backed example once version 0.1.0 is listed in the Terraform Registry. No public CloudLab Works Pulumi install is claimed yet.

From this directory, using Pulumi CLI 3.283.0 or compatible:

```sh
pulumi login --local
pulumi install
pulumi stack init dev
pulumi up --yes
pulumi stack output awsPermissionCount
```

At verification time the AWS onboarding lookup returned four entries. The count can change as the public requirements change. The local backend creates a Pulumi stack record; the lookup itself changes no IAM permissions.

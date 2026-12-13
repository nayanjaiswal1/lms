import type { Metadata } from "next";
import { CreateOrgForm } from "@/app/(app)/org/create/create-org-form";

export const metadata: Metadata = { title: "Create Organization" };

export default function CreateOrgPage() {
  return (
    <div className="page-container-sm">
      <div className="mx-auto max-w-md">
        <header className="mb-6 flex flex-col gap-1">
          <h1 className="page-title">Create organization</h1>
          <p className="page-description">Set up a workspace for your team.</p>
        </header>
        <div className="card-base p-6">
          <CreateOrgForm />
        </div>
      </div>
    </div>
  );
}

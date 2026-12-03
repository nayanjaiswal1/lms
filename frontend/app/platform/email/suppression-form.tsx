"use client";

import { parseAsString, useQueryState } from "nuqs";
import { useState, useTransition } from "react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { EMAIL_SEARCH_MAX } from "@/lib/platform-email";
import { addSuppressionAction } from "./actions";

/** Search the list by address, and block a new one. */
export function SuppressionForm() {
  const [search, setSearch] = useQueryState("search", parseAsString.withDefault("").withOptions({ shallow: false, throttleMs: 400 }));
  const [email, setEmail] = useState("");
  const [pending, startTransition] = useTransition();

  const add = () =>
    startTransition(async () => {
      const result = await addSuppressionAction(email);
      if (result.error) toast.error(result.error);
      else {
        toast.success("Address suppressed.");
        setEmail("");
      }
    });

  return (
    <div className="flex flex-col gap-3 sm:flex-row">
      <Input
        aria-label="Search suppressions"
        className="w-full sm:w-96"
        maxLength={EMAIL_SEARCH_MAX}
        onChange={(e) => void setSearch(e.target.value || null)}
        placeholder="Search by address"
        type="search"
        value={search}
      />
      <form
        className="flex w-full gap-2 sm:ml-auto sm:w-auto"
        onSubmit={(e) => {
          e.preventDefault();
          add();
        }}
      >
        <Input
          aria-label="Address to suppress"
          className="w-full sm:w-72"
          maxLength={EMAIL_SEARCH_MAX}
          onChange={(e) => setEmail(e.target.value)}
          placeholder="Block an address"
          type="email"
          value={email}
        />
        <Button disabled={pending || email.trim() === ""} type="submit">
          {pending ? "Adding…" : "Suppress"}
        </Button>
      </form>
    </div>
  );
}

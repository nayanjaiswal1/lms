"use client";

import { Check } from "lucide-react";
import { motion, useReducedMotion } from "framer-motion";

import { ROLE_COLUMNS, ROLE_MATRIX } from "@/components/landing/org-landing-content";

const GRID = "grid grid-cols-[1.6fr_repeat(4,1fr)] items-center gap-2 px-4 sm:px-6";

export function OrgRolesMock() {
  const reduce = useReducedMotion();
  return (
    <>
    <table className="sr-only">
      <caption>What each role can do</caption>
      <thead>
        <tr>
          <th scope="col">Can they</th>
          {ROLE_COLUMNS.map((role) => (
            <th key={role} scope="col">
              {role}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {ROLE_MATRIX.map(({ label, roles }) => (
          <tr key={label}>
            <th scope="row">{label}</th>
            {ROLE_COLUMNS.map((role) => (
              <td key={role}>{roles.includes(role) ? "Yes" : "No"}</td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
    <div aria-hidden className="mx-auto w-full max-w-2xl overflow-hidden rounded-xl border border-border bg-card text-left shadow-lg">
      <div className={`${GRID} border-b border-border bg-muted py-3 font-mono text-xs uppercase tracking-wider text-muted-foreground`}>
        <span>Can they</span>
        {ROLE_COLUMNS.map((role) => (
          <span className="text-center" key={role}>
            {role}
          </span>
        ))}
      </div>
      <ul className="divide-y divide-border">
        {ROLE_MATRIX.map(({ label, roles }, row) => (
          <li className={`${GRID} py-3.5 text-sm`} key={label}>
            <span className="font-medium">{label}</span>
            {ROLE_COLUMNS.map((role) => (
              <span className="flex justify-center" key={role}>
                {roles.includes(role) ? (
                  <motion.span
                    className="flex h-6 w-6 items-center justify-center rounded-full bg-foreground text-background"
                    initial={{ opacity: reduce ? 1 : 0, scale: reduce ? 1 : 0.6 }}
                    transition={{ delay: 0.2 + row * 0.25, duration: 0.3 }}
                    viewport={{ once: true }}
                    whileInView={{ opacity: 1, scale: 1 }}
                  >
                    <Check className="h-3.5 w-3.5" />
                  </motion.span>
                ) : (
                  <span className="h-1.5 w-1.5 rounded-full bg-border" />
                )}
              </span>
            ))}
          </li>
        ))}
      </ul>
    </div>
    </>
  );
}

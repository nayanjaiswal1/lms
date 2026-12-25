"use client"

import { useState } from "react"
import { Plus, Sparkles, X } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { Input } from "@nayanjaiswal1/kit/ui/input"
import { Label } from "@nayanjaiswal1/kit/ui/label"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@nayanjaiswal1/kit/ui/select"
import { SettingsSection } from "@/components/profile/settings-section"
import { cn } from "@/lib/utils"
import type { MessageKey } from "@/lib/i18n/messages/en"
import { SUGGESTED_SKILLS } from "@/lib/constants"
import type { Skill } from "@/lib/profile/types"
import { useI18n } from "@/lib/i18n/context"

interface Props {
  skills: Skill[]
  addAction: (_prev: unknown, formData: FormData) => Promise<{ error?: string }>
  removeAction: (skillId: string) => Promise<{ error?: string }>
  readonly?: boolean
}

const LEVEL_DOT: Record<Skill["skill_level"], string> = {
  beginner:     "bg-muted-foreground",
  intermediate: "bg-primary/60",
  advanced:     "bg-primary",
}

const LEVEL_LABELS: Record<Skill["skill_level"], MessageKey> = {
  beginner:     "Beginner",
  intermediate: "Intermediate",
  advanced:     "Advanced",
}

const LEVELS = Object.keys(LEVEL_LABELS) as Skill["skill_level"][]
const MAX_SUGGESTIONS = 6

export function SkillsManager({ skills, addAction, removeAction, readonly = false }: Props) {
  const { t, text, plural } = useI18n()
  const [skillName,  setSkillName]  = useState("")
  const [skillLevel, setSkillLevel] = useState<Skill["skill_level"]>("beginner")

  const taken = new Set(skills.map((s) => s.skill_name.trim().toLowerCase()))
  const typed = skillName.trim().toLowerCase()
  const suggestions = SUGGESTED_SKILLS.filter((s) => !taken.has(s.toLowerCase()) && (!typed || s.toLowerCase().includes(typed)) && s.toLowerCase() !== typed).slice(0, MAX_SUGGESTIONS)

  async function handleAdd(formData: FormData) {
    if (taken.has(typed)) {
      toast.error(t("{name} is already on your list.", { name: skillName.trim() }))
      return
    }
    const result = await addAction(undefined, formData)
    if (result.error) {
      toast.error(text(result.error))
      return
    }
    setSkillName("")
    setSkillLevel("beginner")
  }

  return (
    <SettingsSection
      action={
        <span className="text-sm text-muted-foreground">
          {plural({ one: "{count} skill", other: "{count} skills" }, skills.length)}
        </span>
      }
      description={t("Add at least three to complete your profile. The dot shows your level.")}
      id="skills"
      title={t("Skills")}
    >
      {!readonly && (
        <form action={handleAdd} className="mb-6 rounded-lg bg-muted p-4">
          <div className="flex flex-col gap-3 md:flex-row md:items-end">
            <div className="min-w-0 flex-1 space-y-1.5">
              <Label htmlFor="skill-name-input">{t("Skill name")}</Label>
              <Input
                required
                autoComplete="off"
                className="bg-background"
                id="skill-name-input"
                name="skill_name"
                placeholder={t("e.g. TypeScript")}
                value={skillName}
                onChange={(e) => setSkillName(e.target.value)}
              />
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="skill-level-trigger">{t("Level")}</Label>
              <input name="skill_level" type="hidden" value={skillLevel} />
              <Select
                value={skillLevel}
                onValueChange={(v) => setSkillLevel(v as Skill["skill_level"])}
              >
                <SelectTrigger className="w-full bg-background md:w-44" id="skill-level-trigger">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {LEVELS.map((level) => (
                    <SelectItem key={level} value={level}>
                      {t(LEVEL_LABELS[level])}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <Button className="w-full md:w-auto" size="lg" type="submit">
              <Plus aria-hidden="true" className="h-4 w-4" />
              {t("Add skill")}
            </Button>
          </div>
          {suggestions.length > 0 && (
            <fieldset className="mt-3 flex flex-wrap items-center gap-2">
              <legend className="sr-only">{t("Suggested skills")}</legend>
              <span aria-hidden className="text-xs text-muted-foreground">{t("Suggestions:")}</span>
              {suggestions.map((s) => (
                <Button key={s} size="sm" type="button" variant="outline" onClick={() => setSkillName(s)}>
                  {s}
                </Button>
              ))}
            </fieldset>
          )}
        </form>
      )}

      {skills.length === 0 ? (
        <div className="flex flex-col items-center gap-2 rounded-lg border border-dashed border-border px-4 py-8 text-center">
          <Sparkles aria-hidden="true" className="h-6 w-6 text-muted-foreground" />
          <p className="text-sm font-medium text-foreground">{t("No skills yet")}</p>
          <p className="max-w-xs text-sm text-muted-foreground">
            {readonly ? t("Nothing listed here yet.") : t("Type a skill above, or pick one of the suggestions.")}
          </p>
        </div>
      ) : (
        <>
          <ul className="flex flex-wrap gap-2">
            {skills.map((skill) => (
              <li
                className={cn(
                  "inline-flex min-h-11 items-center gap-2 rounded-md border border-border bg-card ps-3 text-sm text-foreground lg:min-h-9",
                  readonly && "pe-3"
                )}
                key={skill.id}
              >
                <span
                  aria-hidden="true"
                  className={cn("h-2 w-2 shrink-0 rounded-full", LEVEL_DOT[skill.skill_level])}
                />
                <span className="min-w-0 break-all">{skill.skill_name}</span>
                <span className="sr-only">({t(LEVEL_LABELS[skill.skill_level])})</span>

                {!readonly && (
                  <form action={() => { void removeAction(skill.id) }} className="contents">
                    <Button
                      aria-label={t("Remove {name}", { name: skill.skill_name })}
                      className="touch-target-dense rounded-md text-muted-foreground transition-colors duration-fast hover:bg-muted hover:text-foreground lg:h-9 lg:w-9"
                      type="submit"
                      variant="unstyled"
                    >
                      <X aria-hidden="true" size={14} />
                    </Button>
                  </form>
                )}
              </li>
            ))}
          </ul>

          <ul aria-label={t("Skill level legend")} className="mt-4 flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
            {LEVELS.map((level) => (
              <li className="inline-flex items-center gap-1.5" key={level}>
                <span aria-hidden="true" className={cn("h-2 w-2 rounded-full", LEVEL_DOT[level])} />
                {t(LEVEL_LABELS[level])}
              </li>
            ))}
          </ul>
        </>
      )}
    </SettingsSection>
  )
}

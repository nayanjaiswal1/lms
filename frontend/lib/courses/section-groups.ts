interface GroupedSection<T extends { group_title: string | null }> {
  section: T;
  isGroupStart: boolean;
}

export function gatherGroups<T extends { group_title: string | null }>(sections: T[]): T[] {
  const first = new Map<string, number>();
  sections.forEach((s, i) => {
    if (s.group_title !== null && !first.has(s.group_title)) first.set(s.group_title, i);
  });
  const rank = (s: T, i: number) => (s.group_title === null ? i : first.get(s.group_title) ?? i);
  return sections
    .map((section, i) => ({ section, rank: rank(section, i) }))
    .sort((a, b) => a.rank - b.rank)
    .map((x) => x.section);
}

export function groupSections<T extends { group_title: string | null }>(sections: T[]): GroupedSection<T>[] {
  const gathered = gatherGroups(sections);
  return gathered.map((section, i) => ({
    section,
    isGroupStart: section.group_title !== null && gathered[i - 1]?.group_title !== section.group_title,
  }));
}

interface GroupedSection<T extends { group_title: string | null }> {
  section: T;
  isGroupStart: boolean;
}

export function groupSections<T extends { group_title: string | null }>(sections: T[]): GroupedSection<T>[] {
  return sections.map((section, i) => ({
    section,
    isGroupStart: section.group_title !== null && sections[i - 1]?.group_title !== section.group_title,
  }));
}

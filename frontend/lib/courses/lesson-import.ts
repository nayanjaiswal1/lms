export interface LessonImportResult {
  lessons: number;
  new_sections: string[];
  errors: { row: number; field: string; message: string }[];
  imported: boolean;
}

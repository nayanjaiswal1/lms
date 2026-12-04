package generator

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
)

const (
	defaultMaxDuration = 60
	defaultMaxResets   = 3
	labFileHeredocTag  = "MFEOF"
	labFileWorkdir     = "/home/labuser/work"
)

func renderLab(out *strings.Builder, o Options, courseID, sectionID string, lab *canonical.Lab) error {
	moduleID := canonical.ID(lab.IDKey, "module")
	labID := canonical.ID(lab.IDKey, "lab")
	estMinutes := lab.EstimatedMinutes
	if estMinutes <= 0 {
		estMinutes = 30
	}

	fmt.Fprintf(out,
		"INSERT INTO course_modules (id, course_id, section_id, title, type, position, estimated_minutes, lab_id, lab_is_required)\nVALUES (%s, %s, %s, %s, 'lab', %s, %s, %s, %s)\nON CONFLICT (id) DO UPDATE SET section_id=EXCLUDED.section_id, title=EXCLUDED.title, position=EXCLUDED.position, estimated_minutes=EXCLUDED.estimated_minutes, lab_id=EXCLUDED.lab_id, lab_is_required=EXCLUDED.lab_is_required, updated_at=now();\n\n",
		sqlString(moduleID), sqlString(courseID), sqlString(sectionID), sqlString(lab.Title), sqlInt(lab.Position), sqlInt(estMinutes),
		sqlString(labID), sqlBool(lab.IsRequired),
	)

	return renderLabRows(out, o, courseID, moduleID, lab.IDKey, lab.Title, &lab.LabSpec)
}

func renderLabRows(out *strings.Builder, o Options, courseID, moduleID, idKey, title string, spec *canonical.LabSpec) error {
	if spec.Recipe != "" {
		return renderRecipeLabRows(out, o, courseID, moduleID, idKey, title, spec)
	}
	labID := canonical.ID(idKey, "lab")

	versioned := o.LabVersion > 0
	version := 1
	versionID := canonical.ID(idKey, "version")
	itemSuffix := ""
	if versioned {
		version = o.LabVersion
		versionID = canonical.ID(idKey, fmt.Sprintf("version:%d", version))
		itemSuffix = fmt.Sprintf(":v%d", version)
	}

	maxDuration := spec.MaxDuration
	if maxDuration <= 0 {
		maxDuration = defaultMaxDuration
	}
	maxResets := spec.MaxResets
	if maxResets <= 0 {
		maxResets = defaultMaxResets
	}
	workspaceLayout := spec.WorkspaceLayout
	if workspaceLayout == "" {
		workspaceLayout = "split"
	}

	setupScript := buildSetupScript(spec)
	runScript := "NULL"
	if strings.TrimSpace(spec.RunScript) != "" {
		runScript = dollarQuote("script", spec.RunScript)
	}
	fmt.Fprintf(out,
		"INSERT INTO lab_definitions (id, org_id, course_id, module_id, scope, title, description, lab_type, environment, preview_port, setup_script, run_script, max_duration, max_resets, hint_penalty_pct, is_required, is_published, published_version_id, workspace_layout, created_by)\nVALUES (%s, %s, %s, %s, 'module', %s, NULL, %s, %s, %s, %s, %s, %s, %s, %s, %s, false, NULL, %s, %s)\nON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, lab_type=EXCLUDED.lab_type, environment=EXCLUDED.environment, preview_port=EXCLUDED.preview_port, setup_script=EXCLUDED.setup_script, run_script=EXCLUDED.run_script, max_duration=EXCLUDED.max_duration, max_resets=EXCLUDED.max_resets, hint_penalty_pct=EXCLUDED.hint_penalty_pct, is_required=EXCLUDED.is_required, workspace_layout=EXCLUDED.workspace_layout, updated_at=now();\n\n",
		sqlString(labID), sqlString(o.OrgID), sqlString(courseID), sqlString(moduleID),
		sqlString(title),
		sqlString(spec.LabType), sqlString(spec.Environment), sqlInt(spec.PreviewPort), dollarQuote("script", setupScript), runScript,
		sqlInt(maxDuration), sqlInt(maxResets), sqlInt(spec.HintPenaltyPct), sqlBool(spec.IsRequired),
		sqlString(workspaceLayout), sqlString(o.CreatorID),
	)

	taskIDs := make([]string, 0, len(spec.Tasks))
	itemIDs := make([]string, 0, len(spec.Tasks))
	for _, task := range spec.Tasks {
		taskIDs = append(taskIDs, sqlString(canonical.ID(idKey, "task:"+task.IDKey)))
		itemIDs = append(itemIDs, sqlString(canonical.ID(idKey, "version-item:"+task.IDKey+itemSuffix)))
	}

	if !o.Additive {
		fmt.Fprintf(out, "DELETE FROM lab_task_version_items WHERE task_version_id = %s%s;\n", sqlString(versionID), notInClause("id", itemIDs))
	}
	if !versioned {
		fmt.Fprintf(out, "UPDATE lab_task_version_items SET position = position + 100000 WHERE task_version_id = %s;\n", sqlString(versionID))
	}
	if !o.Additive {
		fmt.Fprintf(out, "DELETE FROM lab_tasks WHERE lab_id = %s%s;\n", sqlString(labID), notInClause("id", taskIDs))
	}
	fmt.Fprintf(out, "UPDATE lab_tasks SET position = position + 100000 WHERE lab_id = %s;\n\n", sqlString(labID))

	snapshots := make([]taskSnapshotJSON, 0, len(spec.Tasks))
	if len(spec.Tasks) > 0 {
		out.WriteString("INSERT INTO lab_tasks (id, lab_id, position, title, description, verification_script, hint_context, explanation_context, points, is_optional, is_stateful, verify_timeout_seconds)\nVALUES\n")
		rows := make([]string, 0, len(spec.Tasks))
		for i, task := range spec.Tasks {
			taskID := canonical.ID(idKey, "task:"+task.IDKey)
			position := i + 1
			rows = append(rows, fmt.Sprintf(
				"(%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s)",
				sqlString(taskID), sqlString(labID), sqlInt(position),
				sqlString(task.Title), dollarQuote("md", task.Description),
				dollarQuote("script", task.VerificationScript),
				sqlNullableString(task.HintContext), sqlNullableString(task.ExplanationContext),
				sqlInt(task.Points), sqlBool(task.IsOptional), sqlBool(task.IsStateful), sqlNullableInt(task.VerifyTimeoutSeconds),
			))
			snapshots = append(snapshots, taskSnapshotJSON{
				ID: taskID, LabID: labID, Position: position,
				Title: task.Title, Description: task.Description,
				VerificationScript:   task.VerificationScript,
				HintContext:          task.HintContext,
				ExplanationContext:   task.ExplanationContext,
				Points:               task.Points,
				IsOptional:           task.IsOptional,
				IsStateful:           task.IsStateful,
				VerifyTimeoutSeconds: task.VerifyTimeoutSeconds,
			})
		}
		out.WriteString(strings.Join(rows, ",\n"))
		out.WriteString("\nON CONFLICT (id) DO UPDATE SET position=EXCLUDED.position, title=EXCLUDED.title, description=EXCLUDED.description, verification_script=EXCLUDED.verification_script, hint_context=EXCLUDED.hint_context, explanation_context=EXCLUDED.explanation_context, points=EXCLUDED.points, is_optional=EXCLUDED.is_optional, is_stateful=EXCLUDED.is_stateful, verify_timeout_seconds=EXCLUDED.verify_timeout_seconds;\n\n")
	}

	tasksJSON, err := json.Marshal(snapshots)
	if err != nil {
		return fmt.Errorf("renderLabRows: marshaling task snapshots for %q: %w", idKey, err)
	}
	onConflict := "DO UPDATE SET tasks=EXCLUDED.tasks, published_by=EXCLUDED.published_by"
	if versioned {
		onConflict = "DO NOTHING"
	}
	if versioned {
		fmt.Fprintf(out,
			"INSERT INTO lab_task_versions (id, lab_id, version, tasks, published_by, environment, setup_script, run_script, max_duration, max_resets, preview_port, hint_penalty_pct, workspace_layout)\nVALUES (%s, %s, %d, %s::jsonb, %s, %s, %s, %s, %s, %s, %s, %s, %s)\nON CONFLICT (lab_id, version) %s;\n\n",
			sqlString(versionID), sqlString(labID), version, dollarQuote("json", string(tasksJSON)), sqlString(o.CreatorID),
			sqlString(spec.Environment), dollarQuote("script", setupScript), runScript,
			sqlInt(maxDuration), sqlInt(maxResets), sqlInt(spec.PreviewPort), sqlInt(spec.HintPenaltyPct), sqlString(workspaceLayout), onConflict,
		)
	} else {
		fmt.Fprintf(out,
			"INSERT INTO lab_task_versions (id, lab_id, version, tasks, published_by)\nVALUES (%s, %s, %d, %s::jsonb, %s)\nON CONFLICT (lab_id, version) %s;\n\n",
			sqlString(versionID), sqlString(labID), version, dollarQuote("json", string(tasksJSON)), sqlString(o.CreatorID), onConflict,
		)

		fmt.Fprintf(out,
			"UPDATE lab_task_versions v SET environment=l.environment, setup_script=l.setup_script, run_script=l.run_script, max_duration=l.max_duration, max_resets=l.max_resets, preview_port=l.preview_port, hint_penalty_pct=l.hint_penalty_pct, workspace_layout=l.workspace_layout FROM lab_definitions l WHERE v.id = %s AND l.id = v.lab_id;\n\n",
			sqlString(versionID),
		)
	}

	if len(spec.Tasks) > 0 {
		out.WriteString("INSERT INTO lab_task_version_items (id, task_version_id, source_task_id, position, title, description, verification_script, hint_context, explanation_context, points, is_optional, is_stateful, verify_timeout_seconds)\nVALUES\n")
		rows := make([]string, 0, len(spec.Tasks))
		for i, task := range spec.Tasks {
			taskID := canonical.ID(idKey, "task:"+task.IDKey)
			itemID := canonical.ID(idKey, "version-item:"+task.IDKey+itemSuffix)
			rows = append(rows, fmt.Sprintf(
				"(%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s)",
				sqlString(itemID), sqlString(versionID), sqlString(taskID), sqlInt(i+1),
				sqlString(task.Title), dollarQuote("md", task.Description),
				dollarQuote("script", task.VerificationScript),
				sqlNullableString(task.HintContext), sqlNullableString(task.ExplanationContext),
				sqlInt(task.Points), sqlBool(task.IsOptional), sqlBool(task.IsStateful), sqlNullableInt(task.VerifyTimeoutSeconds),
			))
		}
		out.WriteString(strings.Join(rows, ",\n"))
		if versioned {
			out.WriteString("\nON CONFLICT (id) DO NOTHING;\n\n")
		} else {
			out.WriteString("\nON CONFLICT (id) DO UPDATE SET position=EXCLUDED.position, title=EXCLUDED.title, description=EXCLUDED.description, verification_script=EXCLUDED.verification_script, hint_context=EXCLUDED.hint_context, explanation_context=EXCLUDED.explanation_context, points=EXCLUDED.points, is_optional=EXCLUDED.is_optional, is_stateful=EXCLUDED.is_stateful, verify_timeout_seconds=EXCLUDED.verify_timeout_seconds;\n\n")
		}
	}

	guard := " AND published_version_id IS NULL"
	if versioned {
		guard = ""
	}
	fmt.Fprintf(out,
		"UPDATE lab_definitions\nSET is_published = true, published_version_id = %s, updated_at = now()\nWHERE id = %s%s;\n\n",
		sqlString(versionID), sqlString(labID), guard,
	)

	return nil
}

func buildSetupScript(spec *canonical.LabSpec) string {
	var b strings.Builder
	if len(spec.Files) > 0 {
		tag := heredocTag(spec.Files)
		fmt.Fprintf(&b, "mkdir -p %s\n", labFileWorkdir)
		seenDirs := map[string]bool{}
		for _, f := range spec.Files {
			for _, dir := range parentDirs(f.Path) {
				if seenDirs[dir] {
					continue
				}
				seenDirs[dir] = true
				fmt.Fprintf(&b, "mkdir -p %s/%s && chmod 777 %s/%s\n", labFileWorkdir, dir, labFileWorkdir, dir)
			}
			fmt.Fprintf(&b, "cat > %s/%s <<'%s'\n%s\n%s\n", labFileWorkdir, f.Path, tag, f.Content, tag)
			fmt.Fprintf(&b, "chmod 666 %s/%s\n", labFileWorkdir, f.Path)
		}
	}
	b.WriteString(spec.SetupScript)
	return b.String()
}

func heredocTag(files []canonical.LabFile) string {
	tag := labFileHeredocTag
	for n := 1; ; n++ {
		clash := false
		for _, f := range files {
			for _, line := range strings.Split(f.Content, "\n") {
				if strings.TrimSuffix(line, "\r") == tag || line == tag {
					clash = true
				}
			}
		}
		if !clash {
			return tag
		}
		tag = labFileHeredocTag + strconv.Itoa(n)
	}
}

func parentDirs(filePath string) []string {
	var dirs []string
	segments := strings.Split(filePath, "/")
	for i := 1; i < len(segments); i++ {
		dirs = append(dirs, strings.Join(segments[:i], "/"))
	}
	return dirs
}

func notInClause(col string, ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	return " AND " + col + " NOT IN (" + strings.Join(ids, ", ") + ")"
}

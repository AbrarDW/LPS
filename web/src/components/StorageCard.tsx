import { useEffect, useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api, type AppItem } from "../api";
import { Button, Card, ErrorBox, Input } from "./ui";

/** Sets the folder of an app's container that is kept across deploys. */
export function StorageCard({ app, deploying, className }: { app: AppItem; deploying?: boolean; className?: string }) {
  const qc = useQueryClient();
  const [value, setValue] = useState(app.dataPath);
  const [editing, setEditing] = useState(false);
  useEffect(() => {
    if (!editing) setValue(app.dataPath);
  }, [app.dataPath, editing]);

  const save = useMutation({
    mutationFn: (p: string) => api.setAppStorage(app.id, p),
    onSuccess: (x) => {
      setEditing(false);
      qc.setQueryData(["apps", app.id], x);
      qc.invalidateQueries({ queryKey: ["apps"] });
    },
  });
  const dirty = value.trim() !== app.dataPath;

  return (
    <Card title="Persistent storage" className={className}>
      <form
        className="flex flex-col gap-3 text-[13px]"
        onSubmit={(e) => {
          e.preventDefault();
          save.mutate(value.trim());
        }}
      >
        <p className="m-0 text-ink-muted">
          {app.dataPath ? (
            <>
              <code>{app.dataPath}</code> is kept in the volume <code>{app.dataVolume}</code>. Its files survive redeploys and restarts; everything
              else in the container is rebuilt on each deploy.
            </>
          ) : (
            <>
              Nothing is kept: every deploy starts the app from a fresh container. Choose a folder (e.g. <code>/data</code>) for files the app writes,
              like an SQLite database or uploads.
            </>
          )}
        </p>
        <div className="flex flex-wrap gap-2">
          <Input
            className="max-w-[16rem]"
            value={value}
            placeholder="/data"
            spellCheck={false}
            aria-label="Persistent folder"
            onChange={(e) => {
              setEditing(true);
              setValue(e.target.value);
            }}
          />
          <Button type="submit" disabled={!dirty || save.isPending || deploying}>
            {save.isPending ? "Saving…" : "Save & redeploy"}
          </Button>
        </div>
        <span className="text-xs text-ink-muted">
          Empty the field to stop using it: the volume is kept until you delete the app, so its data comes back if you set a folder again.
        </span>
        <ErrorBox error={save.error} />
      </form>
    </Card>
  );
}

"use client";

import { useRef, useState } from "react";
import { useImportCSV } from "@/hooks/mutations/useImportCSV";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Upload, FileText, X } from "lucide-react";
import { cn } from "@/lib/utils";

export function CsvUploader() {
  const inputRef = useRef<HTMLInputElement>(null);
  const [dragOver, setDragOver] = useState(false);
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const importMutation = useImportCSV();

  const handleFile = (file: File) => {
    if (!file.name.endsWith(".csv")) {
      return;
    }
    setSelectedFile(file);
  };

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    setDragOver(false);
    const file = e.dataTransfer.files[0];
    if (file) handleFile(file);
  };

  const handleUpload = () => {
    if (!selectedFile) return;
    importMutation.mutate(selectedFile, {
      onSuccess: () => setSelectedFile(null),
    });
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <Upload className="w-5 h-5 text-primary" />
          Import from CSV
        </CardTitle>
        <CardDescription>
          Upload a <code className="font-mono text-xs bg-muted px-1 rounded">.csv</code> file with{" "}
          <code className="font-mono text-xs bg-muted px-1 rounded">name, email</code> columns.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        {/* Drop zone */}
        <div
          className={cn(
            "border-2 border-dashed rounded-xl p-6 text-center cursor-pointer transition-colors",
            dragOver
              ? "border-primary bg-primary/5"
              : "border-border hover:border-primary/50 hover:bg-muted/30"
          )}
          onDragOver={(e) => { e.preventDefault(); setDragOver(true); }}
          onDragLeave={() => setDragOver(false)}
          onDrop={handleDrop}
          onClick={() => inputRef.current?.click()}
        >
          <input
            ref={inputRef}
            type="file"
            accept=".csv"
            className="hidden"
            onChange={(e) => e.target.files?.[0] && handleFile(e.target.files[0])}
          />
          <Upload className="w-8 h-8 mx-auto mb-2 text-muted-foreground" />
          <p className="text-sm text-muted-foreground">
            Drag & drop a CSV file here, or{" "}
            <span className="text-primary font-medium">browse</span>
          </p>
        </div>

        {/* Selected file preview */}
        {selectedFile && (
          <div className="flex items-center justify-between bg-muted rounded-lg px-3 py-2">
            <div className="flex items-center gap-2 text-sm">
              <FileText className="w-4 h-4 text-primary" />
              <span className="font-medium truncate max-w-[160px]">{selectedFile.name}</span>
              <span className="text-muted-foreground">
                ({(selectedFile.size / 1024).toFixed(1)} KB)
              </span>
            </div>
            <button
              onClick={(e) => { e.stopPropagation(); setSelectedFile(null); }}
              className="text-muted-foreground hover:text-foreground transition-colors"
            >
              <X className="w-4 h-4" />
            </button>
          </div>
        )}

        <Button
          className="w-full"
          disabled={!selectedFile || importMutation.isPending}
          onClick={handleUpload}
        >
          {importMutation.isPending ? "Importing..." : "Import Contacts"}
        </Button>
      </CardContent>
    </Card>
  );
}

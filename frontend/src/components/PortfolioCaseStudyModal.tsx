"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import { Modal } from "@/components/UI";
import { useAuth } from "@/context/AuthContext";
import { PortfolioProject, getProjectGallery } from "@/lib/finishingData";
import {
  MapPin,
  Ruler,
  Clock,
  CheckCircle2,
  ArrowRight,
  ChevronLeft,
  ChevronRight,
} from "lucide-react";

export function PortfolioCaseStudyModal({
  project,
  onClose,
}: {
  project: PortfolioProject | null;
  onClose: () => void;
}) {
  const { currentLang, tr } = useAuth();
  const isAm = currentLang === "amharic";
  const [photoIdx, setPhotoIdx] = useState(0);

  useEffect(() => {
    setPhotoIdx(0);
  }, [project]);

  const photos = project ? getProjectGallery(project) : [];
  const activePhoto = photos[photoIdx] || project?.image || "";

  return (
    <Modal
      open={Boolean(project)}
      onClose={onClose}
      title={project ? project.title : ""}
      maxWidth="max-w-3xl"
    >
      {project && (
        <div className="space-y-5">
          {/* Interactive Multi-Image Gallery Viewer */}
          <div className="space-y-2.5">
            <div className="relative rounded-xl overflow-hidden bg-slate-900">
              <img
                src={activePhoto}
                alt={`${project.title} — photo ${photoIdx + 1}`}
                className={`w-full h-72 sm:h-80 object-cover ${photoIdx === 0 && project.imagePos ? project.imagePos : "object-center"}`}
              />
              {photos.length > 1 && (
                <>
                  <button
                    type="button"
                    onClick={() => setPhotoIdx((photoIdx - 1 + photos.length) % photos.length)}
                    className="absolute left-3 top-1/2 -translate-y-1/2 p-2 rounded-full bg-slate-950/70 text-white hover:bg-slate-950 transition"
                    aria-label="Previous photo"
                  >
                    <ChevronLeft className="w-4 h-4" />
                  </button>
                  <button
                    type="button"
                    onClick={() => setPhotoIdx((photoIdx + 1) % photos.length)}
                    className="absolute right-3 top-1/2 -translate-y-1/2 p-2 rounded-full bg-slate-950/70 text-white hover:bg-slate-950 transition"
                    aria-label="Next photo"
                  >
                    <ChevronRight className="w-4 h-4" />
                  </button>
                  <div className="absolute bottom-3 right-3 px-2.5 py-1 rounded-full bg-slate-950/75 text-white text-[11px] font-semibold">
                    {photoIdx + 1} / {photos.length}
                  </div>
                </>
              )}
            </div>

            {photos.length > 1 && (
              <div className="flex gap-2 overflow-x-auto pb-1">
                {photos.map((url, idx) => (
                  <button
                    key={`${url}-${idx}`}
                    type="button"
                    onClick={() => setPhotoIdx(idx)}
                    className={`relative w-20 h-14 rounded-lg overflow-hidden shrink-0 border-2 transition ${
                      photoIdx === idx
                        ? "border-primary"
                        : "border-transparent opacity-70 hover:opacity-100"
                    }`}
                    style={
                      photoIdx === idx
                        ? { boxShadow: "0 0 0 2px color-mix(in srgb, var(--theme-color) 32%, transparent)" }
                        : undefined
                    }
                  >
                    <img src={url} alt={`Thumbnail ${idx + 1}`} className="w-full h-full object-cover" />
                  </button>
                ))}
              </div>
            )}
          </div>

          <div className="grid grid-cols-3 gap-3 p-3.5 rounded-xl bg-slate-50 dark:bg-slate-800/60 text-xs">
            <div className="flex items-center gap-1.5">
              <MapPin className="w-3.5 h-3.5 text-primary shrink-0" />
              <span>{project.location}</span>
            </div>
            <div className="flex items-center gap-1.5">
              <Ruler className="w-3.5 h-3.5 text-primary shrink-0" />
              <span>{project.areaSqm.toLocaleString()} {isAm ? "ሜ²" : "m²"}</span>
            </div>
            <div className="flex items-center gap-1.5">
              <Clock className="w-3.5 h-3.5 text-primary shrink-0" />
              <span>
                {project.duration} ({project.year})
              </span>
            </div>
          </div>

          <div className="space-y-1.5">
            {project.clientType && (
              <div className="text-xs font-bold uppercase tracking-wider text-primary">{project.clientType}</div>
            )}
            <div className="text-sm font-bold text-slate-900 dark:text-white">{tr("Engineering Challenge & Solution")}</div>
            <p className="text-xs sm:text-sm text-slate-600 dark:text-slate-300 leading-relaxed">{project.challenge}</p>
          </div>

          <div className="space-y-2">
            <div className="text-sm font-bold text-slate-900 dark:text-white">{tr("Key Finishing Deliverables")}</div>
            <ul className="space-y-1.5 text-xs sm:text-sm text-slate-600 dark:text-slate-300">
              {project.deliverables.map((d) => (
                <li key={d} className="flex items-start gap-2">
                  <CheckCircle2 className="w-4 h-4 text-primary shrink-0 mt-0.5" />
                  <span>{d}</span>
                </li>
              ))}
            </ul>
          </div>

          <div className="flex justify-end gap-2 pt-2">
            <button type="button" onClick={onClose} className="btn-secondary text-xs">
              {tr("Close")}
            </button>
            <Link
              href={`/contact?service=${encodeURIComponent(project.sector + " Fit-Out")}`}
              className="btn-primary text-xs"
            >
              {tr("Request Similar Estimate")} <ArrowRight className="w-3.5 h-3.5" />
            </Link>
          </div>
        </div>
      )}
    </Modal>
  );
}

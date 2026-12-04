"use client";

import * as React from "react";

interface CameraVideoProps extends Omit<React.VideoHTMLAttributes<HTMLVideoElement>, "ref"> {
  stream: MediaStream | null;
}

export function CameraVideo({ stream, ...props }: CameraVideoProps) {
  const ref = React.useRef<HTMLVideoElement | null>(null);

  React.useEffect(() => {
    const el = ref.current;
    if (el) el.srcObject = stream;
  }, [stream]);

  return (
    <>
      {/* eslint-disable-next-line jsx-a11y/media-has-caption -- live camera preview, no audio track to caption */}
      <video ref={ref} {...props} />
    </>
  );
}

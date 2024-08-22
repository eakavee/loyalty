'use client';

import { useEffect, useRef, type CSSProperties } from 'react';
import JsBarcode, { type Options } from 'jsbarcode';

export enum Renderer {
  SVG = 'svg',
  IMAGE = 'image',
  CANVAS = 'canvas',
}

interface BarcodeProps {
  /**
   * JSBarcode renderer type
   * @enum
   */
  renderer?: Renderer;
  /**
   * Value to be rendered as barcode
   */
  value: string;
  /**
   * JSBarcode options
   */
  options?: Options;
  style?: CSSProperties;
  className?: string;
}

export function Barcode({
  style,
  className,
  value,
  options,
  renderer = Renderer.SVG,
}: Readonly<BarcodeProps>): React.JSX.Element {
  const containerRef = useRef<never>(null);

  useEffect(() => {
    JsBarcode(containerRef.current, value, options);
  }, [value, options]);

  switch (renderer) {
    case 'canvas':
      return <canvas ref={containerRef} style={style} className={className} />;
    case 'image':
      return (
        <img
          ref={containerRef}
          alt="barcode"
          style={style}
          className={className}
        />
      );
    default:
      return <svg ref={containerRef} style={style} className={className} />;
  }
}

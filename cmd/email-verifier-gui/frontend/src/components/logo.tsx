import icon from "@brand/icon.svg";
import smallIcon from "@brand/icon-small.svg";

const SMALL_SIZE = 24;

/** The app icon. It is always next to the app's name, so screen readers skip it. */
export function Logo({ size }: { size: number }) {
  return <img src={size <= SMALL_SIZE ? smallIcon : icon} width={size} height={size} alt="" draggable={false} />;
}

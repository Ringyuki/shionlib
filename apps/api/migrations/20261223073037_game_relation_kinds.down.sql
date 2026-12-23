DELETE FROM public.game_relations WHERE relation::text IN ('FAN_DISC', 'MAIN_GAME', 'REMAKE', 'ORIGINAL', 'SAME_SERIES');
ALTER TYPE public.game_relation_type RENAME TO game_relation_type_extended;
CREATE TYPE public.game_relation_type AS ENUM ('SEQUEL', 'PREQUEL', 'SIDE_STORY', 'MAIN_STORY', 'VARIANT', 'MAIN_VERSION', 'COLLECTION', 'COLLECTED_WORK', 'SAME_UNIVERSE', 'DIFFERENT_ADAPTATION', 'EXPANSION');
ALTER TABLE public.game_relations ALTER COLUMN relation TYPE public.game_relation_type USING relation::text::public.game_relation_type;
DROP TYPE public.game_relation_type_extended;

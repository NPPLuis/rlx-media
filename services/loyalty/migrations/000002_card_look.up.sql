-- The style of a card also says what a stamp shows, what the stamps stand on
-- and what is behind the logo. Programs saved before this keep their look.
UPDATE programs SET style = jsonb_build_object(
    'stamp_mark', 'icon',
    'icon', 'star',
    'backdrop', 'color',
    'logo_background', style -> 'background'
) || style;

-- Both name the design a background was made from, so there is either both or
-- none.
ALTER TABLE programs ADD CONSTRAINT programs_background_design_check
    CHECK ((background_design_id IS NULL) = (background_design_version IS NULL));

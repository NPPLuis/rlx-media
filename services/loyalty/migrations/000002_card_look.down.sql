ALTER TABLE programs DROP CONSTRAINT programs_background_design_check;
UPDATE programs SET style = style - 'stamp_mark' - 'icon' - 'backdrop' - 'logo_background';

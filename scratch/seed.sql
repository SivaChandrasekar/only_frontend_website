-- Seeding SJ Architects Database

-- 1. Users
DELETE FROM users;
INSERT INTO users (username, password, role) VALUES 
('Shafafrin', '$2a$14$ClCnyFZdKB5jvWmQOCJr9OOBWuXEc1c7fMukXhesy0IDkIMR2wJeq', 'admin');

-- 2. About
DELETE FROM about;
INSERT INTO about (image, title, heading, description) VALUES 
('uploads/building image.jpg', 'SJ Architects', 'Crafting Modern Excellence', 'With over 10 years of experience, we specialize in creating sustainable and aesthetic urban spaces that redefine luxury and functionality.');

-- 3. About Profile
DELETE FROM about_profile;
INSERT INTO about_profile (image, title, description) VALUES 
('uploads/one 2.jpg', 'Lead Architect', 'Our vision is to blend innovation with traditional craftsmanship to create timeless architectural masterpieces.');

-- 4. Experiences
DELETE FROM experiences;
INSERT INTO experiences (year, title, description) VALUES 
('2024', 'Leading Innovation Award', 'Recognized for pioneering sustainable design in corporate architecture.'),
('2022', '100th Project Milestone', 'Completed our 100th successful residential project in Tamil Nadu.'),
('2018', 'Firm Founded', 'SJ Architects was established with a mission to transform urban living.');

-- 5. Feedbacks
DELETE FROM feedbacks;
INSERT INTO feedbacks (client_name, description, company) VALUES 
('Arun Kumar', 'Absolutely stunning designs. They turned our vision into reality with incredible detail.', 'Global Corp India'),
('Priya Sundar', 'Professional and creative. The team at SJ Architects is top-notch.', 'Tech Innovators');

-- 6. Home Sections
DELETE FROM home_sections;
INSERT INTO home_sections (section_type, title, description, image_url, company_name) VALUES 
('Hero', 'Designing the Future', 'Innovative architectural solutions for modern living.', 'uploads/1775933315.jpg', 'SJ Architects'),
('Feature', 'Sustainable Design', 'We prioritize eco-friendly materials and energy-efficient layouts.', 'uploads/building image.jpg', 'SJ Architects');

-- 7. Locations
DELETE FROM locations;
INSERT INTO locations (name, address, city, postal_code, country, lat, lng, zoom, marker_title, marker_color) VALUES 
('Main Office', '123 Architecture Lane, OMR', 'Chennai', '600001', 'India', 13.0827, 80.2707, 12, 'SJ Architects HQ', '#FF5733');

-- 8. Projects
DELETE FROM projects;
INSERT INTO projects (id, title, description, location, cover_image) VALUES 
(1, 'Skyline Corporate Center', 'A 25-story luxury office complex in the heart of the city.', 'Chennai, India', 'uploads/building image.jpg'),
(2, 'Azure Heights Residential', 'Premium residential towers with world-class amenities and park views.', 'Bangalore, India', 'uploads/1775933315.jpg');

-- 9. Project Images
DELETE FROM project_images;
INSERT INTO project_images (project_id, image_url) VALUES 
(1, 'uploads/1775933315.jpg'),
(2, 'uploads/building image.jpg');

-- 10. Videos
DELETE FROM videos;
INSERT INTO videos (title, description, video_url) VALUES 
('Architecture Reel 2024', 'A highlight reel of our most impactful designs from the past year.', 'uploads/reel 03 raw video.mp4');
